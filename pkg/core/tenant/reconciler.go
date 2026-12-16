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
	apitypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	ctrlbuilder "sigs.k8s.io/controller-runtime/pkg/builder"
	ctrlcache "sigs.k8s.io/controller-runtime/pkg/cache"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlapiutil "sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	ctrlcontroller "sigs.k8s.io/controller-runtime/pkg/controller"
	ctrlcontrollerutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrlhandler "sigs.k8s.io/controller-runtime/pkg/handler"
	ctrllog "sigs.k8s.io/controller-runtime/pkg/log"
	ctrlpredicate "sigs.k8s.io/controller-runtime/pkg/predicate"
)

const (
	ConditionReady    = coretypes.ConditionReady
	ConditionDeleting = coretypes.ConditionDeleting
)

const (
	ReadyReasonReady                = "Ready"
	ReadyReasonDependentsNotReady   = "DependentsNotReady"
	ReadyReasonBumpingRevision      = "BumpingRevision"
	ReadyReasonNoApplicationVersion = "NoApplicationVersion"
	ReadyReasonDeleting             = "Deleting"
	ReadyReasonRetrying             = "Retrying"
	ReadyReasonError                = "Error"
	ReadyReasonUnknown              = "Unknown"

	DeletingReasonDeletingDependents = "DeletingDependents"
	DeletingReasonRunningHooks       = "RunningHooks"
	DeletingReasonDeletingHooks      = "DeletingHooks"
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
	dependentsGenerator coretypes.TenantGenerator[A, V, T, O],
) coretypes.TenantReconciler[A, V, T, O] {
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
	dependentsGenerator   coretypes.TenantGenerator[A, V, T, O]
	dependentsReconciler  *correconciler.Reconciler
	backoffs              map[string]*backoff.Backoff
}

func (r *reconcilerImpl[A, V, T, O]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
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

	xtenant := corefacade.Tenant(tenant)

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

		for condType, backoff := range r.backoffs {
			switch condType {
			case ConditionReady:
				if cond := xtenant.Status.GetCondition(condType); cond == nil || cond.Status == metav1.ConditionTrue || err != nil {
					backoff.Forget(request)
				}
			case ConditionDeleting:
				if !ctrlcontrollerutil.ContainsFinalizer(tenant, r.finalizer) {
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
				xtenant.Status.SetCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonRetrying, util.Capitalize(err.Error()))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
			}
		}

		readyCond := xtenant.Status.GetCondition(ConditionReady)
		if err != nil {
			r.client.EventRecorder().Eventf(tenant, nil, corev1.EventTypeWarning, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		} else {
			r.client.EventRecorder().Eventf(tenant, nil, corev1.EventTypeNormal, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, tenant); updateErr != nil {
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

	if tenant.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(tenant, r.finalizer) {
			if err := r.client.Update(ctx, tenant); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	tenantDigest, err := reference.ResolveReferences(ctx, r.client, tenant)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to resolve references: %w", err)
	}

	applicationName := xtenant.Spec.GetApplicationName()
	application := util.New[A]()
	if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: applicationName}, application); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to get application: %w", err)
	}

	currentApplicationVersionRef := xtenant.Status.GetCurrentApplicationVersion()
	processingApplicationVersionRef := xtenant.Status.GetProcessingApplicationVersion()
	nextApplicationVersionRef := xtenant.Status.GetNextApplicationVersion()

	inventory := xtenant.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.tenantGvk.Group, r.tenantGvk.Kind, tenant.GetNamespace(), tenant.GetName())

	if tenant.GetDeletionTimestamp().IsZero() {
		var applicationVersionName string
		if processingApplicationVersionRef != nil {
			applicationVersionName = processingApplicationVersionRef.Name
		} else if currentApplicationVersionRef != nil {
			applicationVersionName = currentApplicationVersionRef.Name
		}

		if applicationVersionName != "" {
			applicationVersion := util.New[V]()
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: applicationVersionName}, applicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to get application version: %w", err)
			}

			dependents, err := r.dependentsGenerator.Generate(application, applicationVersion, tenant)
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
			}
			if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, tenant.GetNamespace(), ownerId, tenantDigest); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
			} else if !ok {
				// TODO: xxx: only process up to a certain timeout?
				// workaround start: for now we kill it immediately if a next version is available
				if nextApplicationVersionRef != nil {
					// go on
				} else {
					xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
					return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, tenantDigest, ReadyReasonDependentsNotReady)}, nil
				}
				// workaround end
			}
		}

		if pinnedApplicationVersionName := xtenant.Spec.GetApplicationVersionName(); pinnedApplicationVersionName != "" {
			pinnedApplicationVersion := util.New[V]()
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: pinnedApplicationVersionName}, pinnedApplicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to get application version: %w", err)
			}
			xpinnedApplicationVersion := corefacade.ApplicationVersion(pinnedApplicationVersion)
			if nextApplicationVersionRef != nil {
				if nextApplicationVersionRef.Name != pinnedApplicationVersionName {
					if xpinnedApplicationVersion.Spec.GetVersion().GreaterThan(nextApplicationVersionRef.Version) {
						nextApplicationVersionRef = &coretypes.Version{
							Name:    pinnedApplicationVersionName,
							Version: xpinnedApplicationVersion.Spec.GetVersion(),
						}
						xtenant.Status.SetNextApplicationVersion(nextApplicationVersionRef)
					} else if xpinnedApplicationVersion.Spec.GetVersion().LessThan(nextApplicationVersionRef.Version) {
						return ctrl.Result{}, fmt.Errorf("requeested application version %s is lower than the next application version %s", pinnedApplicationVersionName, nextApplicationVersionRef.Name)
					}
				}
			} else if processingApplicationVersionRef != nil {
				if processingApplicationVersionRef.Name != pinnedApplicationVersionName {
					if xpinnedApplicationVersion.Spec.GetVersion().GreaterThan(processingApplicationVersionRef.Version) {
						nextApplicationVersionRef = &coretypes.Version{
							Name:    pinnedApplicationVersionName,
							Version: xpinnedApplicationVersion.Spec.GetVersion(),
						}
						xtenant.Status.SetNextApplicationVersion(nextApplicationVersionRef)
					} else if xpinnedApplicationVersion.Spec.GetVersion().LessThan(processingApplicationVersionRef.Version) {
						return ctrl.Result{}, fmt.Errorf("requeested application version %s is lower than the processing application version %s", pinnedApplicationVersionName, processingApplicationVersionRef.Name)
					}
				}
			} else if currentApplicationVersionRef != nil {
				if currentApplicationVersionRef.Name != pinnedApplicationVersionName {
					if xpinnedApplicationVersion.Spec.GetVersion().GreaterThan(currentApplicationVersionRef.Version) {
						nextApplicationVersionRef = &coretypes.Version{
							Name:    pinnedApplicationVersionName,
							Version: xpinnedApplicationVersion.Spec.GetVersion(),
						}
						xtenant.Status.SetNextApplicationVersion(nextApplicationVersionRef)
					} else if xpinnedApplicationVersion.Spec.GetVersion().LessThan(currentApplicationVersionRef.Version) {
						return ctrl.Result{}, fmt.Errorf("requeested application version %s is lower than the current application version %s", pinnedApplicationVersionName, currentApplicationVersionRef.Name)
					}
				}
			} else {
				nextApplicationVersionRef = &coretypes.Version{
					Name:    pinnedApplicationVersionName,
					Version: xpinnedApplicationVersion.Spec.GetVersion(),
				}
				xtenant.Status.SetNextApplicationVersion(nextApplicationVersionRef)
			}
		}

		var events []string

		if observedDigest := xtenant.Status.GetObservedDigest(); observedDigest == "" {
			events = append(events, coretypes.EventCreate)
			xtenant.Status.SetObservedDigest(tenantDigest)
		} else if tenantDigest != observedDigest {
			events = append(events, coretypes.EventUpdate)
			xtenant.Status.SetObservedDigest(tenantDigest)
		}

		if processingApplicationVersionRef != nil {
			currentApplicationVersionRef = processingApplicationVersionRef
			xtenant.Status.SetCurrentApplicationVersion(currentApplicationVersionRef)
			processingApplicationVersionRef = nil
			xtenant.Status.SetProcessingApplicationVersion(processingApplicationVersionRef)
		}
		if nextApplicationVersionRef != nil {
			processingApplicationVersionRef = nextApplicationVersionRef
			xtenant.Status.SetProcessingApplicationVersion(processingApplicationVersionRef)
			nextApplicationVersionRef = nil
			xtenant.Status.SetNextApplicationVersion(nextApplicationVersionRef)
			if currentApplicationVersionRef != nil {
				// note: EventUpdate could be in the list, but EventCreate can't be (due to the way they are set)
				events = append(events, coretypes.EventUpgrade)
			}
		}
		if len(events) > 0 {
			xtenant.Status.SetRevision(xtenant.Status.GetRevision() + 1)
			xtenant.Status.SetEvents(events)
			// xxx: check ready condition message
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonBumpingRevision, "Processing next revision")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
		if currentApplicationVersionRef == nil {
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonNoApplicationVersion, "No application version defined (yet)")
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, tenantDigest, ReadyReasonNoApplicationVersion)}, nil
		}
		xtenant.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")
		return ctrl.Result{RequeueAfter: requeueIntervalWhenReady}, nil
	} else {
		xtenant.Status.SetEvents([]string{coretypes.EventDelete})
		if xtenant.Status.AddCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingDependents, "Waiting for dependents to be gone") {
			xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting tenant")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}

		// TODO: xxx: we might postpone deletion of dependents to the end (after running hooks); however, this would reuqire a second
		// inventory attribute in the status
		switch xtenant.Status.GetCondition(ConditionDeleting).Reason {
		case DeletingReasonDeletingDependents:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete dependents: %w", err)
			} else if !ok {
				xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting dependents")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, tenantDigest, DeletingReasonDeletingDependents)}, nil
			}
			xtenant.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonRunningHooks, "Running hooks")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonRunningHooks:
			var applicationVersionName string
			applicationVersion := util.New[V]()
			// TODO: xxx: which version should be used for deletion
			if currentApplicationVersionRef != nil {
				applicationVersionName = currentApplicationVersionRef.Name
			} else if processingApplicationVersionRef != nil {
				applicationVersionName = processingApplicationVersionRef.Name
			} else {
				return ctrl.Result{}, fmt.Errorf("no (current or processing) application version reference found")
			}
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: tenant.GetNamespace(), Name: applicationVersionName}, applicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to get application version: %w", err)
			}
			// note: this Generate() call is special because it's called with tenant having a deletion timestamp; caution: references might be not loaded
			hooks, err := r.dependentsGenerator.Generate(application, applicationVersion, tenant)
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to generate hooks: %w", err)
			}
			if ok, err := r.dependentsReconciler.Apply(ctx, inventory, hooks, tenant.GetNamespace(), ownerId, tenantDigest); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to apply hooks: %w", err)
			} else if !ok {
				// TODO: xxx: only process up to a certain timeout?
				xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Running deletion hooks")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, tenantDigest, DeletingReasonRunningHooks)}, nil
			}
			xtenant.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingHooks, "Deleting hooks")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeletingHooks:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete hooks: %w", err)
			} else if !ok {
				xtenant.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting deletion hooks")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, tenantDigest, DeletingReasonDeletingHooks)}, nil
			}
			xtenant.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeleted, "Deletion completed")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeleted:
			if ctrlcontrollerutil.RemoveFinalizer(tenant, r.finalizer) {
				if err := r.client.Update(ctx, tenant); err != nil {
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

	r.fieldIndices[coretypes.CacheKeyApplication] = func(obj ctrlclient.Object) []string {
		return []string{corefacade.Tenant(obj).Spec.GetApplicationName()}
	}
	r.fieldIndices[coretypes.CacheKeyApplicationVersion] = func(obj ctrlclient.Object) []string {
		if currentApplicationVersion := corefacade.Tenant(obj).Status.GetCurrentApplicationVersion(); currentApplicationVersion == nil {
			return nil
		} else {
			return []string{currentApplicationVersion.Name}
		}
	}
	for indexKey, indexFunc := range r.fieldIndices {
		if err := cache.IndexField(context.TODO(), t, indexKey, indexFunc); err != nil {
			return fmt.Errorf("failed to setup field index %s: %w", indexKey, err)
		}
	}
	r.cache = cache

	return blder.
		For(t, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			predicate.ObservedGenerationZeroPredicate[T]{},
		))).
		Watches(o, ctrlhandler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object ctrlclient.Object) []ctrl.Request {
			xobject := facade.New[tenantReferrer, coretypes.Status](object)
			return []ctrl.Request{{NamespacedName: apitypes.NamespacedName{
				Namespace: xobject.GetNamespace(),
				Name:      xobject.Spec.GetTenantName(),
			}}}
		}), ctrlbuilder.WithPredicates(
			// TODO: or use something like ConditionReadyPredicate (or just ReadyPredicate)
			predicate.ConditionChangedPredicate[O]{},
		)).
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
