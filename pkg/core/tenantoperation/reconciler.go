package tenantoperation

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/sap/app-operator-runtime/internal/backoff"
	"github.com/sap/app-operator-runtime/internal/client"
	corefacade "github.com/sap/app-operator-runtime/internal/facade/core"
	"github.com/sap/app-operator-runtime/internal/predicate"
	"github.com/sap/app-operator-runtime/internal/reference"
	"github.com/sap/app-operator-runtime/internal/util"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
	corcluster "github.com/sap/component-operator-runtime/pkg/cluster"
	correconciler "github.com/sap/component-operator-runtime/pkg/reconciler"
	cortypes "github.com/sap/component-operator-runtime/pkg/types"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlbuilder "sigs.k8s.io/controller-runtime/pkg/builder"
	ctrlcache "sigs.k8s.io/controller-runtime/pkg/cache"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlapiutil "sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	ctrlcontrollerutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrllog "sigs.k8s.io/controller-runtime/pkg/log"
	ctrlpredicate "sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	ConditionReady    = coretypes.ConditionReady
	ConditionDeleting = coretypes.ConditionDeleting
)

const (
	ReadyReasonReady              = "Ready"
	ReadyReasonDependentsNotReady = "DependentsNotReady"
	ReadyReasonDeleting           = "Deleting"
	ReadyReasonRetrying           = "Retrying"
	ReadyReasonError              = "Error"
	ReadyReasonUnknown            = "Unknown"

	DeletingReasonDeletingDependents = "DeletingDependents"
	DeletingReasonDeleted            = "Deleted"
)

const (
	immediately                 = time.Millisecond
	requeueIntervalWhenReady    = 10 * time.Minute
	requeueIntervalWhenRetrying = 10 * time.Second
)

const (
	actionReconcile = "Reconcile"
)

func NewReconciler[A coretypes.Application, V coretypes.ApplicationVersion, T coretypes.Tenant, O coretypes.TenantOperation](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator coretypes.TenantOperationGenerator[A, V, T, O],
) coretypes.TenantOperationReconciler[A, V, T, O] {
	return &reconcilerImpl[A, V, T, O]{
		name:                name,
		schemeBuilder:       schemeBuilder,
		fieldIndices:        fieldIndices,
		dependentsGenerator: dependentsGenerator,
		backoffs: map[string]*backoff.Backoff{
			ConditionReady:    backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionDeleting: backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
		},
	}
}

type reconcilerImpl[A coretypes.Application, V coretypes.ApplicationVersion, T coretypes.Tenant, O coretypes.TenantOperation] struct {
	name                  string
	schemeBuilder         *runtime.SchemeBuilder
	client                corcluster.Client
	cache                 ctrlcache.Cache
	fieldIndices          map[string]ctrlcacheapi.IndexerFunc
	finalizer             string
	applicationGvk        schema.GroupVersionKind
	applicationVersionGvk schema.GroupVersionKind
	tenantGvk             schema.GroupVersionKind
	tenantOperationGvk    schema.GroupVersionKind
	dependentsGenerator   coretypes.TenantOperationGenerator[A, V, T, O]
	dependentsReconciler  *correconciler.Reconciler
	backoffs              map[string]*backoff.Backoff
}

func (r *reconcilerImpl[A, V, T, O]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
	log := ctrllog.FromContext(ctx)
	log.V(1).Info("running reconcile")

	tenantOperation := util.New[O]()
	if err := r.client.Get(ctx, request.NamespacedName, tenantOperation); err != nil {
		if apierrors.IsNotFound(err) {
			log.V(1).Info("not found; ignoring")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("unexpected get error: %w", err)
	}

	xtenantOperation := corefacade.TenantOperation(tenantOperation)

	savedConditions := maps.Collect(func(yield func(string, *metav1.Condition) bool) {
		for cond := range xtenantOperation.Status.EachCondition() {
			if !yield(cond.Type, cond.DeepCopy()) {
				return
			}
		}
	})

	skipStatusUpdate := false
	defer func() {
		now := metav1.Now()

		xtenantOperation.Status.SetObservedGeneration(tenantOperation.GetGeneration())

		xtenantOperation.Status.AddCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonUnknown, "Waiting for reconciliation to complete")

		for cond := range xtenantOperation.Status.EachCondition() {
			cond.ObservedGeneration = tenantOperation.GetGeneration()
			if savedCond, ok := savedConditions[cond.Type]; !ok || cond.Status != savedCond.Status {
				cond.LastTransitionTime = now
			}
		}

		for condType, backoff := range r.backoffs {
			switch condType {
			case ConditionReady:
				if cond := xtenantOperation.Status.GetCondition(condType); cond == nil || cond.Status == metav1.ConditionTrue || err != nil {
					backoff.Forget(request)
				}
			case ConditionDeleting:
				if !ctrlcontrollerutil.ContainsFinalizer(tenantOperation, r.finalizer) {
					backoff.Forget(request)
				}
			default:
				panic(fmt.Sprintf("unexpected condition type: %s", condType))
			}
		}

		if err != nil {
			if retriableErr, ok := errors.AsType[cortypes.RetriableError](err); ok {
				log.V(1).Info("requeuing due to retriable error", "error", err.Error())
				retryAfter := retriableErr.RetryAfter()
				if retryAfter == nil || *retryAfter == 0 {
					retryAfter = new(requeueIntervalWhenRetrying)
				}
				xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonRetrying, util.Capitalize(err.Error()))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
			}
		}

		readyCond := xtenantOperation.Status.GetCondition(ConditionReady)
		if err != nil {
			r.client.EventRecorder().Eventf(tenantOperation, nil, corev1.EventTypeWarning, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		} else {
			r.client.EventRecorder().Eventf(tenantOperation, nil, corev1.EventTypeNormal, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, tenantOperation); updateErr != nil {
			if retriableError, ok := errors.AsType[cortypes.RetriableError](updateErr); ok {
				// xxx
				log.V(1).Info("error updating status, retrying", "requeue", result.Requeue || result.RequeueAfter > 0, "requeueAfter", result.RequeueAfter.String(), "error", updateErr.Error())
				retryAfter := retriableError.RetryAfter()
				if retryAfter == nil || *retryAfter == 0 {
					retryAfter = new(requeueIntervalWhenRetrying)
				}
				retryAfter = new(util.AddJitter(*retryAfter, 1, 5))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				// xxx
				log.V(1).Info("error updating status, not retrying")
				result = ctrl.Result{}
				err = errors.Join(err, fmt.Errorf("failed to update status: %w", updateErr))
			}
		}
	}()

	if tenantOperation.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(tenantOperation, r.finalizer) {
			if err := r.client.Update(ctx, tenantOperation); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	tenantOperationDigest, err := reference.ResolveReferences(ctx, r.client, tenantOperation)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to resolve references: %w", err)
	}

	inventory := xtenantOperation.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.applicationVersionGvk.Group, r.applicationVersionGvk.Kind, tenantOperation.GetNamespace(), tenantOperation.GetName())

	if tenantOperation.GetDeletionTimestamp().IsZero() {
		tenantName := xtenantOperation.Spec.GetTenantName()
		tenant := util.New[T]()
		if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenantOperation.GetNamespace(), Name: tenantName}, tenant); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to get tenant: %w", err)
		}
		// xtenant := corefacade.Tenant(tenant)

		applicationVersionName := xtenantOperation.Spec.GetApplicationVersionName()
		applicationVersion := util.New[V]()
		if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenantOperation.GetNamespace(), Name: applicationVersionName}, applicationVersion); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to get application version: %w", err)
		}
		xapplicationVersion := corefacade.ApplicationVersion(applicationVersion)

		applicationName := xapplicationVersion.Spec.GetApplicationName()
		application := util.New[A]()
		if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenantOperation.GetNamespace(), Name: applicationName}, application); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to get application: %w", err)
		}
		// xapplication := corefacade.Application(application)

		dependents, err := r.dependentsGenerator.Generate(application, applicationVersion, tenant, tenantOperation)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
		}
		if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, tenantOperation.GetNamespace(), ownerId, tenantOperationDigest); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
		} else if !ok {
			xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, tenantOperationDigest, ReadyReasonDependentsNotReady)}, nil
		}

		xtenantOperation.Status.SetObservedDigest(tenantOperationDigest)
		xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")
		return ctrl.Result{RequeueAfter: requeueIntervalWhenReady}, nil
	} else {
		if xtenantOperation.Status.AddCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingDependents, "Waiting for dependents to be gone") {
			xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting tenant operation")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}

		switch xtenantOperation.Status.GetCondition(ConditionDeleting).Reason {
		case DeletingReasonDeletingDependents:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete dependents: %w", err)
			} else if !ok {
				xtenantOperation.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting dependents")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, tenantOperationDigest, DeletingReasonDeletingDependents)}, nil
			}
			xtenantOperation.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeleted, "Deletion completed")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeleted:
			if ctrlcontrollerutil.RemoveFinalizer(tenantOperation, r.finalizer) {
				if err := r.client.Update(ctx, tenantOperation); err != nil {
					return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
				}
				skipStatusUpdate = true
			}
		}
		return ctrl.Result{}, nil
	}
}

func (r *reconcilerImpl[A, V, T, O]) SetupWithManagerAndBuilder(mgr ctrl.Manager, blder *ctrl.Builder) error {
	config := mgr.GetConfig()
	cache := mgr.GetCache()

	// TODO: use better names
	clientName := r.name
	fieldOwner := r.name
	finalizer := r.name
	dependentsClientName := r.name
	dependentsFieldOwner := r.name
	dependentsFinalizer := r.name

	clnt, err := client.New(clientName, config, r.schemeBuilder, fieldOwner)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	dependentsClient, err := client.New(dependentsClientName, config, r.schemeBuilder, dependentsFieldOwner)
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
	o := util.New[O]()
	if gvk, err := ctrlapiutil.GVKForObject(a, clnt.Scheme()); err == nil {
		r.applicationGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for application: %w", err)
	}
	if gvk, err := ctrlapiutil.GVKForObject(v, clnt.Scheme()); err == nil {
		r.applicationVersionGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for application version: %w", err)
	}
	if gvk, err := ctrlapiutil.GVKForObject(t, clnt.Scheme()); err == nil {
		r.tenantGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for tenant: %w", err)
	}
	if gvk, err := ctrlapiutil.GVKForObject(o, clnt.Scheme()); err == nil {
		r.tenantOperationGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for tenant operation: %w", err)
	}

	for indexKey, indexFunc := range r.fieldIndices {
		if err := cache.IndexField(context.TODO(), o, indexKey, indexFunc); err != nil {
			return fmt.Errorf("failed to setup field index %s: %w", indexKey, err)
		}
	}
	r.cache = cache

	return blder.
		For(o, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			predicate.ObservedGenerationZeroPredicate[O]{},
		))).
		Named(r.name).
		Complete(r)
}

func (r *reconcilerImpl[A, V, T, O]) SetupWithManagerAndOptions(mgr ctrl.Manager, options ctrlcontroller.Options) error {
	return r.SetupWithManagerAndBuilder(mgr,
		ctrl.NewControllerManagedBy(mgr).Named(r.name).WithOptions(options),
	)
}

func (r *reconcilerImpl[A, V, T, O]) SetupWithManager(mgr ctrl.Manager) error {
	return r.SetupWithManagerAndOptions(mgr,
		ctrlcontroller.Options{
			MaxConcurrentReconciles: 5,
		},
	)
}
