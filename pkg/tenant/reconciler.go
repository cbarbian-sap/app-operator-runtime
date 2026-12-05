package tenant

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
	ReadyReasonReady                 = "Ready"
	ReadyReasonDependentsNotReady    = "DependentsNotReady"
	ReadyReasonProcessingNextVersion = "ProcessingNextVersion"
	ReadyReasonError                 = "Error"
	ReadyReasonUnknown               = "Unknown"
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
	dependentsGenerator   types.TenantGenerator[A, V, T]
	dependentsReconciler  *correconciler.Reconciler
	backoff               *backoff.Backoff
}

func NewReconciler[A types.Application, V types.ApplicationVersion, T types.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator types.TenantGenerator[A, V, T],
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

	tenant := util.New[T]()
	if err = r.client.Get(ctx, request.NamespacedName, tenant); err != nil {
		if apierrors.IsNotFound(err) {
			log.V(1).Info("not found; ignoring")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("unexpected get error: %w", err)
	}
	xtenant := facade.Tenant(tenant)

	savedConditions := maps.Collect(func(yield func(string, *metav1.Condition) bool) {
		for cond := range xtenant.Status.EachCondition() {
			if !yield(cond.Type, cond.DeepCopy()) {
				return
			}
		}
	})

	skipStatusUpdate := false
	defer func() {
		now := metav1.Now()

		xtenant.Status.SetObservedGeneration(tenant.GetGeneration())

		xtenant.Status.AddCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonUnknown, "Waiting for reconciliation to complete")

		for cond := range xtenant.Status.EachCondition() {
			cond.ObservedGeneration = tenant.GetGeneration()
			if savedCond, ok := savedConditions[cond.Type]; !ok || cond.Status != savedCond.Status {
				cond.LastTransitionTime = now
			}
		}

		// TODO: add retriable errors
		if err != nil {
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
		}

		if xtenant.Status.GetCondition(ConditionReady).Status == metav1.ConditionTrue || err != nil {
			r.backoff.Forget(request)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, tenant); updateErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to update status: %w", updateErr))
		}
	}()

	if tenant.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(tenant, r.finalizer) {
			if err := r.client.Update(ctx, tenant); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	applicationName := xtenant.Spec.GetApplicationName()
	application := util.New[A]()
	if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: applicationName}, application); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to get application: %w", err)
	}

	applicationVersions := make(map[string]V)
	for _, ref := range []*types.Version{xtenant.Status.GetCurrentApplicationVersion(), xtenant.Status.GetProcessingApplicationVersion(), xtenant.Status.GetNextApplicationVersion()} {
		if ref != nil {
			applicationVersion := util.New[V]()
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: ref.Name}, applicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to get application version: %w", err)
			}
			applicationVersions[ref.Name] = applicationVersion
		}
	}

	inventory := xtenant.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.tenantGvk.Group, r.tenantGvk.Kind, tenant.GetNamespace(), tenant.GetName())
	tenantDigest := "xxx"

	if tenant.GetDeletionTimestamp().IsZero() {
		dependents, err := r.dependentsGenerator.Generate(application, applicationVersions, tenant)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
		}
		if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, tenant.GetNamespace(), ownerId, tenantDigest); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
		} else if !ok {
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
			return ctrl.Result{RequeueAfter: r.backoff.Next(request, tenantDigest, ConditionReady, ReadyReasonDependentsNotReady)}, nil
		}

		processingTenantVersionRef := xtenant.Status.GetProcessingApplicationVersion()
		nextTenantVersionRef := xtenant.Status.GetNextApplicationVersion()
		if processingTenantVersionRef != nil {
			xtenant.Status.SetCurrentApplicationVersion(processingTenantVersionRef)
			xtenant.Status.SetProcessingApplicationVersion(nil)
		}
		if nextTenantVersionRef != nil {
			xtenant.Status.SetProcessingApplicationVersion(nextTenantVersionRef)
			xtenant.Status.SetNextApplicationVersion(nil)
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonProcessingNextVersion, "Processing next application version")
			return ctrl.Result{RequeueAfter: r.backoff.Next(request, tenantDigest, ConditionReady, ReadyReasonProcessingNextVersion)}, nil
		}

		xtenant.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")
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

	return blder.For(t, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
		ctrlpredicate.AnnotationChangedPredicate{},
		ctrlpredicate.GenerationChangedPredicate{},
		ctrlpredicate.Funcs{
			UpdateFunc: func(e ctrlevent.UpdateEvent) bool {
				// TODO: check if e.ObjectNew IsNil?
				return facade.Tenant(e.ObjectNew.(T)).Status.GetObservedGeneration() == 0
			},
		},
	))).Named(r.name).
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
