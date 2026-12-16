package application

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
	ConditionReady                   = coretypes.ConditionReady
	ConditionApplicationVersionReady = "ApplicationVersionReady"
	ConditionAllTenantsReady         = "AllTenantsReady"
	ConditionDeleting                = coretypes.ConditionDeleting
)

const (
	ReadyReasonReady              = "Ready"
	ReadyReasonDependentsNotReady = "DependentsNotReady"
	ReadyReasonDeletionBlocked    = "DeletionBlocked"
	ReadyReasonDeleting           = "Deleting"
	ReadyReasonRetrying           = "Retrying"
	ReadyReasonError              = "Error"
	ReadyReasonUnknown            = "Unknown"

	ApplicationVersionReadyReasonReady                             = "Ready"
	ApplicationVersionReadyReasonNoApplicationVersion              = "NoCurrentApplicationVersion"
	ApplicationVersionReadyReasonCurrentApplicationVersionBumped   = "CurrentApplicationVersionBumped"
	ApplicationVersionReadyReasonCurrentApplicationVersionNotReady = "CurrentApplicationVersionNotReady"
	ApplicationVersionReadyReasonNextApplicationVersionNotReady    = "NextApplicationVersionNotReady"
	ApplicationVersionReadyReasonUnknown                           = "Unknown"

	AllTenantsReadyReasonReady              = "Ready"
	AllTenantsReadyReasonNotAllTenantsReady = "NotAllTenantsReady"
	AllTenantsReadyReasonUnknown            = "Unknown"

	DeletingReasonDeletingApplicationVersions = "DeletingApplicationVersions"
	DeletingReasonDeletingDependents          = "DeletingDependents"
	DeletingReasonDeleted                     = "Deleted"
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
	dependentsGenerator coretypes.ApplicationGenerator[A],
) coretypes.ApplicationReconciler[A, V, T] {
	return &reconcilerImpl[A, V, T]{
		name:                name,
		schemeBuilder:       schemeBuilder,
		fieldIndices:        fieldIndices,
		dependentsGenerator: dependentsGenerator,
		backoffs: map[string]*backoff.Backoff{
			ConditionReady:                   backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionApplicationVersionReady: backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionAllTenantsReady:         backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionDeleting:                backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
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
	dependentsGenerator   coretypes.ApplicationGenerator[A]
	dependentsReconciler  *correconciler.Reconciler
	backoffs              map[string]*backoff.Backoff
}

func (r *reconcilerImpl[A, V, T]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
	log := ctrllog.FromContext(ctx)
	log.V(1).Info("running reconcile")

	application := util.New[A]()
	if err := r.client.Get(ctx, request.NamespacedName, application); err != nil {
		if apierrors.IsNotFound(err) {
			log.V(1).Info("not found; ignoring")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("unexpected get error: %w", err)
	}

	xapplication := corefacade.Application(application)

	savedConditions := maps.Collect(func(yield func(string, *metav1.Condition) bool) {
		for cond := range xapplication.Status.EachCondition() {
			if !yield(cond.Type, cond.DeepCopy()) {
				return
			}
		}
	})

	skipStatusUpdate := false
	defer func() {
		now := metav1.Now()

		xapplication.Status.SetObservedGeneration(application.GetGeneration())

		xapplication.Status.AddCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonUnknown, "Waiting for reconciliation to complete")
		xapplication.Status.AddCondition(ConditionApplicationVersionReady, metav1.ConditionUnknown, ApplicationVersionReadyReasonUnknown, "Waiting for reconciliation to complete")
		xapplication.Status.AddCondition(ConditionAllTenantsReady, metav1.ConditionUnknown, AllTenantsReadyReasonUnknown, "Waiting for reconciliation to complete")

		for cond := range xapplication.Status.EachCondition() {
			cond.ObservedGeneration = application.GetGeneration()
			if savedCond, ok := savedConditions[cond.Type]; !ok || cond.Status != savedCond.Status {
				cond.LastTransitionTime = now
			}
		}

		for condType, backoff := range r.backoffs {
			switch condType {
			case ConditionReady, ConditionApplicationVersionReady, ConditionAllTenantsReady:
				if cond := xapplication.Status.GetCondition(condType); cond == nil || cond.Status == metav1.ConditionTrue || err != nil {
					backoff.Forget(request)
				}
			case ConditionDeleting:
				if !ctrlcontrollerutil.ContainsFinalizer(application, r.finalizer) {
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
				xapplication.Status.SetCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonRetrying, util.Capitalize(err.Error()))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
			}
		}

		readyCond := xapplication.Status.GetCondition(ConditionReady)
		if err != nil {
			r.client.EventRecorder().Eventf(application, nil, corev1.EventTypeWarning, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		} else {
			r.client.EventRecorder().Eventf(application, nil, corev1.EventTypeNormal, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, application); updateErr != nil {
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

	if application.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(application, r.finalizer) {
			if err := r.client.Update(ctx, application); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	applicationDigest, err := reference.ResolveReferences(ctx, r.client, application)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to resolve references: %w", err)
	}

	tenantList, err := util.NewList[T](r.client.Scheme())
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to allocate tenant list: %w", err)
	}
	if err := r.cache.List(ctx, tenantList,
		ctrlclient.InNamespace(application.GetNamespace()),
		ctrlclient.MatchingFields{coretypes.CacheKeyApplication: application.GetName()},
	); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to list tenants: %w", err)
	}
	tenants, err := util.ExtractList[T](tenantList)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to extract tenants from list: %w", err)
	}

	inventory := xapplication.Status.GetInventory()
	ownerId := fmt.Sprintf("%s/%s/%s/%s", r.applicationGvk.Group, r.applicationGvk.Kind, application.GetNamespace(), application.GetName())

	if application.GetDeletionTimestamp().IsZero() {
		dependents, err := r.dependentsGenerator.Generate(application)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
		}
		if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, application.GetNamespace(), ownerId, applicationDigest); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
		} else if !ok {
			xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, applicationDigest, ReadyReasonDependentsNotReady)}, nil
		}

		xapplication.Status.SetObservedDigest(applicationDigest)
		xapplication.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")

		var currentApplicationVersion V
		var xcurrentApplicationVersion corefacade.ApplicationVersionFacade
		currentApplicationVersionRef := xapplication.Status.GetCurrentApplicationVersion()
		if currentApplicationVersionRef != nil {
			currentApplicationVersion = util.New[V]()
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: application.GetNamespace(), Name: currentApplicationVersionRef.Name}, currentApplicationVersion); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to get current application version: %w", err)
			}
			xcurrentApplicationVersion = corefacade.ApplicationVersion(currentApplicationVersion)
			// TODO: is this safety check really necessary?
			if xcurrentApplicationVersion.Spec.GetVersion() != currentApplicationVersionRef.Version {
				panic("referenced current application version has mismatching version")
			}
		}

		var nextApplicationVersion V
		var xnextApplicationVersion corefacade.ApplicationVersionFacade
		nextApplicationVersionRef := xapplication.Status.GetNextApplicationVersion()
		if nextApplicationVersionRef != nil {
			nextApplicationVersion = util.New[V]()
			if err := r.client.Get(ctx, ctrlclient.ObjectKey{Namespace: application.GetNamespace(), Name: nextApplicationVersionRef.Name}, nextApplicationVersion); err != nil {
				if apierrors.IsNotFound(err) {
					xapplication.Status.SetNextApplicationVersion(nil)
					return ctrl.Result{RequeueAfter: immediately}, nil
				} else {
					return ctrl.Result{}, fmt.Errorf("failed to get next application version: %w", err)
				}
			}
			xnextApplicationVersion = corefacade.ApplicationVersion(nextApplicationVersion)
			// TODO: is this safety check really necessary?
			if xnextApplicationVersion.Spec.GetVersion() != nextApplicationVersionRef.Version {
				panic("referenced next application version has mismatching version")
			}
		}

		if nextApplicationVersionRef != nil {
			if xnextApplicationVersion.IsReady() {
				xapplication.Status.SetCurrentApplicationVersion(nextApplicationVersionRef)
				xapplication.Status.SetNextApplicationVersion(nil)
				xapplication.Status.SetCondition(ConditionApplicationVersionReady, metav1.ConditionFalse, ApplicationVersionReadyReasonCurrentApplicationVersionBumped, "Current application version bumped")
				return ctrl.Result{RequeueAfter: immediately}, nil
			} else {
				xapplication.Status.SetCondition(ConditionApplicationVersionReady, metav1.ConditionFalse, ApplicationVersionReadyReasonNextApplicationVersionNotReady, "Waiting for next application version to be ready")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionApplicationVersionReady].Next(request, applicationDigest, ApplicationVersionReadyReasonNextApplicationVersionNotReady)}, nil
			}
		}

		numTenants := len(tenants)
		if currentApplicationVersionRef == nil {
			if numTenants > 0 {
				xapplication.Status.SetCondition(ConditionApplicationVersionReady, metav1.ConditionFalse, ApplicationVersionReadyReasonNoApplicationVersion, "No (current or next) application version found but tenants exist")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionApplicationVersionReady].Next(request, applicationDigest, ApplicationVersionReadyReasonNoApplicationVersion)}, nil
			}
		} else {
			if !xcurrentApplicationVersion.IsReady() {
				xapplication.Status.SetCondition(ConditionApplicationVersionReady, metav1.ConditionFalse, ApplicationVersionReadyReasonCurrentApplicationVersionNotReady, "Waiting for current application version to be ready")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionApplicationVersionReady].Next(request, applicationDigest, ApplicationVersionReadyReasonCurrentApplicationVersionNotReady)}, nil
			}
		}

		xapplication.Status.SetCondition(ConditionApplicationVersionReady, metav1.ConditionTrue, ApplicationVersionReadyReasonReady, "Current application version ready")

		// TODO: all versions must be guaranteed to be a valid semver string
		numUnreadyTenants := 0
		for _, tenant := range tenants {
			xtenant := corefacade.Tenant(tenant)
			if !xtenant.IsReady() {
				numUnreadyTenants++
			}
			if xtenant.Spec.GetApplicationVersionName() != "" {
				// don't bump tenants which explicitly pin their application version through their spec
				continue
			}
			currentTenantVersionRef := xtenant.Status.GetCurrentApplicationVersion()
			processingTenantVersionRef := xtenant.Status.GetProcessingApplicationVersion()
			if processingTenantVersionRef != nil && currentApplicationVersionRef.Version.GreaterThan(processingTenantVersionRef.Version) ||
				processingTenantVersionRef == nil && (currentTenantVersionRef == nil || currentApplicationVersionRef.Version.GreaterThan(currentTenantVersionRef.Version)) {
				if !util.Equal(currentApplicationVersionRef, xtenant.Status.GetNextApplicationVersion()) {
					xtenant.Status.SetNextApplicationVersion(currentApplicationVersionRef)
					xtenant.Status.SetObservedGeneration(0)
					if err := r.client.Status().Update(ctx, tenant); err != nil {
						return ctrl.Result{}, fmt.Errorf("failed to update tenant status: %w", err)
					}
				}
			}
		}

		if numUnreadyTenants > 0 {
			xapplication.Status.SetCondition(ConditionAllTenantsReady, metav1.ConditionFalse, AllTenantsReadyReasonNotAllTenantsReady, "Not all tenants are ready")
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionAllTenantsReady].Next(request, applicationDigest, AllTenantsReadyReasonNotAllTenantsReady)}, nil
		}

		xapplication.Status.SetCondition(ConditionAllTenantsReady, metav1.ConditionTrue, AllTenantsReadyReasonReady, "All tenants are ready")
		return ctrl.Result{RequeueAfter: requeueIntervalWhenReady}, nil
	} else {
		if len(tenants) > 0 {
			xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeletionBlocked, "Deletion blocked because at least one tenant exists")
			return ctrl.Result{RequeueAfter: requeueIntervalWhenDeletionBlocked}, nil
		}

		if xapplication.Status.AddCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingApplicationVersions, "Waiting for application versions to be gone") {
			xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting application")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}

		switch xapplication.Status.GetCondition(ConditionDeleting).Reason {
		case DeletingReasonDeletingApplicationVersions:
			applicationVersionList, err := util.NewList[V](r.client.Scheme())
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to allocate application version list: %w", err)
			}
			if err := r.cache.List(ctx, applicationVersionList,
				ctrlclient.InNamespace(application.GetNamespace()),
				ctrlclient.MatchingFields{coretypes.CacheKeyApplication: application.GetName()},
			); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to list application versions: %w", err)
			}
			applicationVersions, err := util.ExtractList[V](applicationVersionList)
			if err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to extract application versions from list: %w", err)
			}
			numDeleted := 0
			for _, applicationVersion := range applicationVersions {
				if applicationVersion.GetDeletionTimestamp().IsZero() {
					if err := r.client.Delete(ctx, applicationVersion); err == nil {
						numDeleted++
					} else if !apierrors.IsNotFound(err) {
						return ctrl.Result{}, fmt.Errorf("failed to delete application version: %w", err)
					}
				} else {
					numDeleted++
				}
			}
			if numDeleted > 0 {
				xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting application versions")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, applicationDigest, DeletingReasonDeletingApplicationVersions)}, nil
			}
			xapplication.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingDependents, "Waiting for dependents to be gone")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeletingDependents:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete dependents: %w", err)
			} else if !ok {
				xapplication.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting dependents")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, applicationDigest, DeletingReasonDeletingDependents)}, nil
			}
			xapplication.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeleted, "Deletion completed")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeleted:
			if ctrlcontrollerutil.RemoveFinalizer(application, r.finalizer) {
				if err := r.client.Update(ctx, application); err != nil {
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

	for indexKey, indexFunc := range r.fieldIndices {
		if err := cache.IndexField(context.TODO(), a, indexKey, indexFunc); err != nil {
			return fmt.Errorf("failed to setup field index %s: %w", indexKey, err)
		}
	}
	r.cache = cache

	return blder.
		For(a, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			predicate.ObservedGenerationZeroPredicate[A]{},
		))).
		Watches(v, ctrlhandler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object ctrlclient.Object) []ctrl.Request {
			xobject := facade.New[applicationReferrer, coretypes.Status](object)
			return []ctrl.Request{{NamespacedName: apitypes.NamespacedName{
				Namespace: xobject.GetNamespace(),
				Name:      xobject.Spec.GetApplicationName(),
			}}}
		}), ctrlbuilder.WithPredicates(
			// TODO: or use something like ConditionReadyPredicate (or just ReadyPredicate)
			predicate.ConditionChangedPredicate[V]{},
		)).
		Watches(t, ctrlhandler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object ctrlclient.Object) []ctrl.Request {
			xobject := facade.New[applicationReferrer, coretypes.Status](object)
			return []ctrl.Request{{NamespacedName: apitypes.NamespacedName{
				Namespace: xobject.GetNamespace(),
				Name:      xobject.Spec.GetApplicationName(),
			}}}
		}), ctrlbuilder.WithPredicates(
			// TODO: or use something like ConditionReadyPredicate (or just ReadyPredicate)
			predicate.ConditionChangedPredicate[T]{},
		)).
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
