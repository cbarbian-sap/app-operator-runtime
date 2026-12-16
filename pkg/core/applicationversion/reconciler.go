package applicationversion

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/sap/app-operator-runtime/internal/backoff"
	"github.com/sap/app-operator-runtime/internal/client"
	corefacade "github.com/sap/app-operator-runtime/internal/facade/core"
	predicate "github.com/sap/app-operator-runtime/internal/predicate"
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
	ReadyReasonDeletionBlocked    = "DeletionBlocked"
	ReadyReasonDeleting           = "Deleting"
	ReadyReasonRetrying           = "Retrying"
	ReadyReasonError              = "Error"
	ReadyReasonUnknown            = "Unknown"

	DeletingReasonDeletingDependents = "DeletingDependents"
	DeletingReasonDeleted            = "Deleted"
)

const (
	immediately                        = time.Millisecond
	requeueIntervalWhenReady           = 10 * time.Minute
	requeueIntervalWhenDeletionBlocked = 1 * time.Minute
	requeueIntervalWhenRetrying        = 10 * time.Second
)

const (
	actionReconcile = "Reconcile"
)

func NewReconciler[A coretypes.Application, V coretypes.ApplicationVersion, T coretypes.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator coretypes.ApplicationVersionGenerator[A, V],
) coretypes.ApplicationVersionReconciler[A, V, T] {
	return &reconcilerImpl[A, V, T]{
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

type reconcilerImpl[A coretypes.Application, V coretypes.ApplicationVersion, T coretypes.Tenant] struct {
	name                  string
	schemeBuilder         *runtime.SchemeBuilder
	client                corcluster.Client
	cache                 ctrlcache.Cache
	fieldIndices          map[string]ctrlcacheapi.IndexerFunc
	finalizer             string
	applicationGvk        schema.GroupVersionKind
	applicationVersionGvk schema.GroupVersionKind
	tenantGvk             schema.GroupVersionKind
	dependentsGenerator   coretypes.ApplicationVersionGenerator[A, V]
	dependentsReconciler  *correconciler.Reconciler
	backoffs              map[string]*backoff.Backoff
}

func (r *reconcilerImpl[A, V, T]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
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

	xapplicationVersion := corefacade.ApplicationVersion(applicationVersion)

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

		for condType, backoff := range r.backoffs {
			switch condType {
			case ConditionReady:
				if cond := xapplicationVersion.Status.GetCondition(condType); cond == nil || cond.Status == metav1.ConditionTrue || err != nil {
					backoff.Forget(request)
				}
			case ConditionDeleting:
				if !ctrlcontrollerutil.ContainsFinalizer(applicationVersion, r.finalizer) {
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
				xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonRetrying, util.Capitalize(err.Error()))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
			}
		}

		readyCond := xapplicationVersion.Status.GetCondition(ConditionReady)
		if err != nil {
			r.client.EventRecorder().Eventf(applicationVersion, nil, corev1.EventTypeWarning, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		} else {
			r.client.EventRecorder().Eventf(applicationVersion, nil, corev1.EventTypeNormal, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, applicationVersion); updateErr != nil {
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

	if applicationVersion.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(applicationVersion, r.finalizer) {
			if err := r.client.Update(ctx, applicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	applicationVersionDigest, err := reference.ResolveReferences(ctx, r.client, applicationVersion)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to resolve references: %w", err)
	}

	applicationName := xapplicationVersion.Spec.GetApplicationName()
	application := util.New[A]()
	if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: applicationVersion.GetNamespace(), Name: applicationName}, application); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to get application: %w", err)
	}
	xapplication := corefacade.Application(application)

	inventory := xapplicationVersion.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.applicationVersionGvk.Group, r.applicationVersionGvk.Kind, applicationVersion.GetNamespace(), applicationVersion.GetName())

	if applicationVersion.GetDeletionTimestamp().IsZero() {
		// TODO: all versions must be guaranteed to be a valid semver string
		applicationVersionName := applicationVersion.GetName()
		applicationVersionVersion := xapplicationVersion.Spec.GetVersion()
		currentApplicationVersionRef := xapplication.Status.GetCurrentApplicationVersion()
		nextApplicationVersionRef := xapplication.Status.GetNextApplicationVersion()
		if nextApplicationVersionRef != nil && applicationVersionVersion.GreaterThan(nextApplicationVersionRef.Version) ||
			nextApplicationVersionRef == nil && (currentApplicationVersionRef == nil || applicationVersionVersion.GreaterThan(currentApplicationVersionRef.Version)) {
			nextApplicationVersionRef = &coretypes.Version{
				Name:    applicationVersionName,
				Version: applicationVersionVersion,
			}
			if !util.Equal(nextApplicationVersionRef, xapplication.Status.GetNextApplicationVersion()) {
				xapplication.Status.SetNextApplicationVersion(nextApplicationVersionRef)
				xapplication.Status.SetObservedGeneration(0)
				if err := r.client.Status().Update(ctx, application); err != nil {
					return ctrl.Result{}, fmt.Errorf("failed to update application status: %w", err)
				}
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
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, applicationVersionDigest, ReadyReasonDependentsNotReady)}, nil
		}

		xapplicationVersion.Status.SetObservedDigest(applicationVersionDigest)
		xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")
		return ctrl.Result{RequeueAfter: requeueIntervalWhenReady}, nil
	} else {
		tenantList, err := util.NewList[T](r.client.Scheme())
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to allocate tenant list: %w", err)
		}
		if err := r.cache.List(ctx, tenantList,
			ctrlclient.InNamespace(applicationVersion.GetNamespace()),
			ctrlclient.MatchingFields{coretypes.CacheKeyApplicationVersion: applicationVersion.GetName()},
			ctrlclient.Limit(1),
		); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to list tenants: %w", err)
		}
		tenants, err := util.ExtractList[T](tenantList)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to extract tenants from list: %w", err)
		}
		if len(tenants) > 0 {
			xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeletionBlocked, "Deletion blocked because this application version is used by at least one tenant")
			return ctrl.Result{RequeueAfter: requeueIntervalWhenDeletionBlocked}, nil
		}
		if currentApplicationVersionRef := xapplication.Status.GetCurrentApplicationVersion(); currentApplicationVersionRef != nil &&
			currentApplicationVersionRef.Name == applicationVersion.GetName() &&
			application.GetDeletionTimestamp().IsZero() {
			xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeletionBlocked, "Deletion blocked because this application version is current for its application")
			return ctrl.Result{RequeueAfter: requeueIntervalWhenDeletionBlocked}, nil
		}

		if xapplicationVersion.Status.AddCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingDependents, "Waiting for dependents to be gone") {
			xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting application version")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}

		switch xapplicationVersion.Status.GetCondition(ConditionDeleting).Reason {
		case DeletingReasonDeletingDependents:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete dependents: %w", err)
			} else if !ok {
				xapplicationVersion.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting dependents")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, applicationVersionDigest, DeletingReasonDeletingDependents)}, nil
			}
			xapplicationVersion.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeleted, "Deletion completed")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeleted:
			if ctrlcontrollerutil.RemoveFinalizer(applicationVersion, r.finalizer) {
				if err := r.client.Update(ctx, applicationVersion); err != nil {
					return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
				}
				skipStatusUpdate = true
			}
		}
		return ctrl.Result{}, nil
	}
}

func (r *reconcilerImpl[A, V, T]) SetupWithManagerAndBuilder(mgr ctrl.Manager, blder *ctrl.Builder) error {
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

	r.fieldIndices[coretypes.CacheKeyApplication] = func(obj ctrlclient.Object) []string {
		return []string{corefacade.ApplicationVersion(obj).Spec.GetApplicationName()}
	}
	for indexKey, indexFunc := range r.fieldIndices {
		if err := cache.IndexField(context.TODO(), v, indexKey, indexFunc); err != nil {
			return fmt.Errorf("failed to setup field index %s: %w", indexKey, err)
		}
	}
	r.cache = cache

	return blder.
		For(v, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			predicate.ObservedGenerationZeroPredicate[V]{},
		))).
		Named(r.name).
		Complete(r)
}

func (r *reconcilerImpl[A, V, T]) SetupWithManagerAndOptions(mgr ctrl.Manager, options ctrlcontroller.Options) error {
	return r.SetupWithManagerAndBuilder(mgr,
		ctrl.NewControllerManagedBy(mgr).Named(r.name).WithOptions(options),
	)
}

func (r *reconcilerImpl[A, V, T]) SetupWithManager(mgr ctrl.Manager) error {
	return r.SetupWithManagerAndOptions(mgr,
		ctrlcontroller.Options{
			MaxConcurrentReconciles: 5,
		},
	)
}
