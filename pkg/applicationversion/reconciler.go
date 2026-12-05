package applicationversion

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/sap/app-operator-runtime/internal/backoff"
	"github.com/sap/app-operator-runtime/internal/client"
	"github.com/sap/app-operator-runtime/internal/facade"
	"github.com/sap/app-operator-runtime/internal/util"
	"github.com/sap/app-operator-runtime/pkg/types"
	corcluster "github.com/sap/component-operator-runtime/pkg/cluster"
	correconciler "github.com/sap/component-operator-runtime/pkg/reconciler"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlbuilder "sigs.k8s.io/controller-runtime/pkg/builder"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	ctrlcontrollerutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrlevent "sigs.k8s.io/controller-runtime/pkg/event"
	ctrllog "sigs.k8s.io/controller-runtime/pkg/log"
	ctrlpredicate "sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	ConditionReady = types.ConditionReady
)

const (
	ReadyReasonReady              = "Ready"
	ReadyReasonDependentsNotReady = "DependentsNotReady"
	ReadyReasonError              = "Error"
	ReadyReasonUnknown            = "Unknown"
)

const (
	immediately     = time.Millisecond
	requeueInterval = 10 * time.Minute
)

type Reconciler[A types.Application, V types.ApplicationVersion, T types.Tenant] struct {
	name                  string
	config                *rest.Config
	schemeBuilder         *runtime.SchemeBuilder
	client                corcluster.Client
	finalizer             string
	applicationGvk        schema.GroupVersionKind
	applicationVersionGvk schema.GroupVersionKind
	tenantGvk             schema.GroupVersionKind
	dependentsGenerator   types.ApplicationVersionGenerator[A, V]
	dependentsReconciler  *correconciler.Reconciler
	backoff               *backoff.Backoff
}

func NewReconciler[A types.Application, V types.ApplicationVersion, T types.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator types.ApplicationVersionGenerator[A, V],
) *Reconciler[A, V, T] {
	return &Reconciler[A, V, T]{
		name:                name,
		config:              config,
		schemeBuilder:       schemeBuilder,
		dependentsGenerator: dependentsGenerator,
		backoff:             backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
	}
}

func (r *Reconciler[A, V, T]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
	log := ctrllog.FromContext(ctx)
	log.V(1).Info("running reconcile")

	applicationVersion := util.New[V]()
	if err := r.client.Get(ctx, request.NamespacedName, applicationVersion); err != nil {
		if apierrors.IsNotFound(err) {
			log.V(1).Info("not found; ignoring")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("unexpected get error: %w", err)
	}
	xapplicationVersion := facade.ApplicationVersion(applicationVersion)

	savedConditions := maps.Collect(func(yield func(string, *metav1.Condition) bool) {
		for cond := range xapplicationVersion.Status.EachCondition() {
			if !yield(cond.Type, cond.DeepCopy()) {
				return
			}
		}
	})

	skipStatusUpdate := false
	defer func() {
		now := metav1.Now()

		xapplicationVersion.Status.SetObservedGeneration(applicationVersion.GetGeneration())

		xapplicationVersion.Status.AddCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonUnknown, "Waiting for reconciliation to complete")

		for cond := range xapplicationVersion.Status.EachCondition() {
			cond.ObservedGeneration = applicationVersion.GetGeneration()
			if savedCond, ok := savedConditions[cond.Type]; !ok || cond.Status != savedCond.Status {
				cond.LastTransitionTime = now
			}
		}

		// TODO: add retriable errors
		if err != nil {
			xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
		}

		if xapplicationVersion.Status.GetCondition(ConditionReady).Status == metav1.ConditionTrue || err != nil {
			r.backoff.Forget(request)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, applicationVersion); updateErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to update status: %w", updateErr))
		}
	}()

	if applicationVersion.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(applicationVersion, r.finalizer) {
			if err := r.client.Update(ctx, applicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	applicationName := xapplicationVersion.Spec.GetApplicationName()
	application := util.New[A]()
	if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: applicationVersion.GetNamespace(), Name: applicationName}, application); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to get application: %w", err)
	}
	xapplication := facade.Application(application)

	inventory := xapplicationVersion.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.applicationVersionGvk.Group, r.applicationVersionGvk.Kind, applicationVersion.GetNamespace(), applicationVersion.GetName())
	applicationVersionDigest := "xxx"

	if applicationVersion.GetDeletionTimestamp().IsZero() {
		// TODO: all versions must be guaranteed to be a valid semver string
		applicationVersionName := applicationVersion.GetName()
		applicationVersionVersion := xapplicationVersion.Spec.GetVersion()
		currentApplicationVersionRef := xapplication.Status.GetCurrentApplicationVersion()
		nextApplicationVersionRef := xapplication.Status.GetNextApplicationVersion()
		if nextApplicationVersionRef != nil && applicationVersionVersion.GreaterThan(nextApplicationVersionRef.Version) ||
			nextApplicationVersionRef == nil && (currentApplicationVersionRef == nil || applicationVersionVersion.GreaterThan(currentApplicationVersionRef.Version)) {
			xapplication.Status.SetNextApplicationVersion(&types.Version{Name: applicationVersionName, Version: applicationVersionVersion})
			xapplication.Status.SetObservedGeneration(0)
			if err := r.client.Status().Update(ctx, application); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update application status: %w", err)
			}
		}

		dependents, err := r.dependentsGenerator.Generate(application, applicationVersion)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
		}
		if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, applicationVersion.GetNamespace(), ownerId, applicationVersionDigest); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
		} else if !ok {
			xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
			return ctrl.Result{RequeueAfter: r.backoff.Next(request, applicationVersionDigest, ConditionReady, ReadyReasonDependentsNotReady)}, nil
		}

		xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")
		return ctrl.Result{RequeueAfter: requeueInterval}, nil
	} else {
		return ctrl.Result{}, nil
	}
}

func (r *Reconciler[A, V, T]) SetupWithManagerAndBuilder(mgr ctrl.Manager, blder *ctrl.Builder) error {
	// TODO: use better names
	clientName := r.name
	fieldOwner := r.name
	finalizer := r.name
	dependentsClientName := r.name
	dependentsFieldOwner := r.name
	dependentsFinalizer := r.name

	clnt, err := client.New(clientName, r.config, r.schemeBuilder, fieldOwner)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	dependentsClient, err := client.New(dependentsClientName, r.config, nil, dependentsFieldOwner)
	if err != nil {
		return fmt.Errorf("failed to create dependents client: %w", err)
	}

	dependentsReconciler := correconciler.NewReconciler(r.name, dependentsClient, correconciler.ReconcilerOptions{
		FieldOwner:              &dependentsFieldOwner,
		Finalizer:               &dependentsFinalizer,
		UpdatePolicy:            new(correconciler.UpdatePolicySsaOverride),
		MissingNamespacesPolicy: new(correconciler.MissingNamespacesPolicyDoNotCreate),
		// ReapplyInterval *time.Duration,
		// Metrics ReconcilerMetrics
	})

	r.client = clnt
	r.finalizer = finalizer
	r.dependentsReconciler = dependentsReconciler

	a := util.New[A]()
	v := util.New[V]()
	t := util.New[T]()
	if gvk, err := apiutil.GVKForObject(a, clnt.Scheme()); err == nil {
		r.applicationGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for application: %w", err)
	}
	if gvk, err := apiutil.GVKForObject(v, clnt.Scheme()); err == nil {
		r.applicationVersionGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for application: %w", err)
	}
	if gvk, err := apiutil.GVKForObject(t, clnt.Scheme()); err == nil {
		r.tenantGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for application: %w", err)
	}

	return blder.
		For(v, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			ctrlpredicate.Funcs{
				UpdateFunc: func(e ctrlevent.UpdateEvent) bool {
					// TODO: check if e.ObjectNew IsNil?
					return facade.ApplicationVersion(e.ObjectNew.(V)).Status.GetObservedGeneration() == 0
				},
			},
		))).
		Named(r.name).
		Complete(r)
}

func (r *Reconciler[A, V, T]) SetupWithManagerAndOptions(mgr ctrl.Manager, options ctrlcontroller.Options) error {
	return r.SetupWithManagerAndBuilder(mgr,
		ctrl.NewControllerManagedBy(mgr).Named(r.name).WithOptions(options),
	)
}

func (r *Reconciler[A, V, T]) SetupWithManager(mgr ctrl.Manager) error {
	return r.SetupWithManagerAndOptions(mgr,
		ctrlcontroller.Options{
			MaxConcurrentReconciles: 5,
		},
	)
}
