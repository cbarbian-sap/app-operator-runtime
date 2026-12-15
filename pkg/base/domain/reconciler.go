package domain

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/sap/app-operator-runtime/internal/backoff"
	"github.com/sap/app-operator-runtime/internal/client"
	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/predicate"
	"github.com/sap/app-operator-runtime/internal/reference"
	"github.com/sap/app-operator-runtime/internal/util"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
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

func NewClusterReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, D basetypes.Domain, W basetypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator basetypes.DomainGenerator[D],
	systemNamespace string,
) basetypes.DomainReconciler[A, V, T, D] {
	return &reconcilerImpl[A, V, T, D]{
		name:                name,
		schemeBuilder:       schemeBuilder,
		isNamespaced:        false,
		dependentsGenerator: dependentsGenerator,
		systemNamespace:     systemNamespace,
		backoffs: map[string]*backoff.Backoff{
			ConditionReady:    backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionDeleting: backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
		},
	}
}

func NewNamespacedReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, D basetypes.Domain, W basetypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator basetypes.DomainGenerator[D],
) basetypes.DomainReconciler[A, V, T, D] {
	return &reconcilerImpl[A, V, T, D]{
		name:                name,
		schemeBuilder:       schemeBuilder,
		fieldIndices:        fieldIndices,
		isNamespaced:        true,
		dependentsGenerator: dependentsGenerator,
		backoffs: map[string]*backoff.Backoff{
			ConditionReady:    backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
			ConditionDeleting: backoff.NewBackoff(backoff.NewDefaultRateLimiter(10 * time.Second)),
		},
	}
}

type reconcilerImpl[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, D basetypes.Domain] struct {
	name                  string
	schemeBuilder         *runtime.SchemeBuilder
	client                corcluster.Client
	cache                 ctrlcache.Cache
	fieldIndices          map[string]ctrlcacheapi.IndexerFunc
	finalizer             string
	applicationGvk        schema.GroupVersionKind
	applicationVersionGvk schema.GroupVersionKind
	tenantGvk             schema.GroupVersionKind
	domainGvk             schema.GroupVersionKind
	isNamespaced          bool
	dependentsGenerator   basetypes.DomainGenerator[D]
	dependentsReconciler  *correconciler.Reconciler
	systemNamespace       string
	backoffs              map[string]*backoff.Backoff
}

func (r *reconcilerImpl[A, V, T, D]) Reconcile(ctx context.Context, request ctrl.Request) (result ctrl.Result, err error) {
	log := ctrllog.FromContext(ctx)
	log.V(1).Info("running reconcile")

	domain := util.New[D]()
	if err := r.client.Get(ctx, request.NamespacedName, domain); err != nil {
		if apierrors.IsNotFound(err) {
			log.V(1).Info("not found; ignoring")
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, fmt.Errorf("unexpected get error: %w", err)
	}

	xdomain := basefacade.Domain(domain)

	if isNamespaced, err := r.client.IsObjectNamespaced(domain); err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to determine if object is namespaced: %w", err)
	} else if r.isNamespaced && !isNamespaced {
		return ctrl.Result{}, fmt.Errorf("expected a namespaced object, but got a cluster-scoped object")
	} else if !r.isNamespaced && isNamespaced {
		return ctrl.Result{}, fmt.Errorf("expected a cluster-scoped object, but got a namespaced object")
	}

	savedConditions := maps.Collect(func(yield func(string, *metav1.Condition) bool) {
		for cond := range xdomain.Status.EachCondition() {
			if !yield(cond.Type, cond.DeepCopy()) {
				return
			}
		}
	})

	skipStatusUpdate := false
	defer func() {
		now := metav1.Now()

		xdomain.Status.SetObservedGeneration(domain.GetGeneration())

		xdomain.Status.AddCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonUnknown, "Waiting for reconciliation to complete")

		for cond := range xdomain.Status.EachCondition() {
			cond.ObservedGeneration = domain.GetGeneration()
			if savedCond, ok := savedConditions[cond.Type]; !ok || cond.Status != savedCond.Status {
				cond.LastTransitionTime = now
			}
		}

		for condType, backoff := range r.backoffs {
			switch condType {
			case ConditionReady:
				if cond := xdomain.Status.GetCondition(condType); cond == nil || cond.Status == metav1.ConditionTrue || err != nil {
					backoff.Forget(request)
				}
			case ConditionDeleting:
				if !ctrlcontrollerutil.ContainsFinalizer(domain, r.finalizer) {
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
				xdomain.Status.SetCondition(ConditionReady, metav1.ConditionUnknown, ReadyReasonRetrying, util.Capitalize(err.Error()))
				result = ctrl.Result{RequeueAfter: *retryAfter}
				err = nil
			} else {
				xdomain.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonError, util.Capitalize(err.Error()))
			}
		}

		readyCond := xdomain.Status.GetCondition(ConditionReady)
		if err != nil {
			r.client.EventRecorder().Eventf(domain, nil, corev1.EventTypeWarning, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		} else {
			r.client.EventRecorder().Eventf(domain, nil, corev1.EventTypeNormal, readyCond.Reason, actionReconcile, "%s", readyCond.Message)
		}

		if skipStatusUpdate {
			return
		}

		if updateErr := r.client.Status().Update(ctx, domain); updateErr != nil {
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

	if domain.GetDeletionTimestamp().IsZero() {
		if ctrlcontrollerutil.AddFinalizer(domain, r.finalizer) {
			if err := r.client.Update(ctx, domain); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
			}
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
	}

	domainDigest, err := reference.ResolveReferences(ctx, r.client, domain)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("failed to resolve references: %w", err)
	}

	inventory := xdomain.Status.GetInventory()
	ownerId := ""
	if r.isNamespaced {
		ownerId = fmt.Sprintf("%s/%s/%s/%s", r.domainGvk.Group, r.domainGvk.Kind, domain.GetNamespace(), domain.GetName())
	} else {
		ownerId = fmt.Sprintf("%s/%s/%s", r.domainGvk.Group, r.domainGvk.Kind, domain.GetName())
	}

	if domain.GetDeletionTimestamp().IsZero() {
		dependents, err := r.dependentsGenerator.Generate(domain)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to generate dependents: %w", err)
		}
		dependentsNamespace := ""
		if r.isNamespaced {
			dependentsNamespace = domain.GetNamespace()
		} else {
			dependentsNamespace = r.systemNamespace
		}
		if ok, err := r.dependentsReconciler.Apply(ctx, inventory, dependents, dependentsNamespace, ownerId, domainDigest); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply dependents: %w", err)
		} else if !ok {
			xdomain.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDependentsNotReady, "Waiting for dependents to be ready")
			return ctrl.Result{RequeueAfter: r.backoffs[ConditionReady].Next(request, domainDigest, ReadyReasonDependentsNotReady)}, nil
		}

		xdomain.Status.SetObservedDigest(domainDigest)
		xdomain.Status.SetCondition(ConditionReady, metav1.ConditionTrue, ReadyReasonReady, "All dependents are ready")

		return ctrl.Result{RequeueAfter: requeueIntervalWhenReady}, nil
	} else {
		applicationVersionList, err := util.NewList[V](r.client.Scheme())
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to allocate application version list: %w", err)
		}
		tenantList, err := util.NewList[T](r.client.Scheme())
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to allocate tenant list: %w", err)
		}
		if r.isNamespaced {
			if err := r.cache.List(ctx, applicationVersionList,
				ctrlclient.InNamespace(domain.GetNamespace()),
				ctrlclient.MatchingFields{basetypes.CacheKeyRefDomains: util.ObjectKey(r.domainGvk, domain.GetName())},
				ctrlclient.Limit(1),
			); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to list referring application versions: %w", err)
			}
			if err := r.cache.List(ctx, tenantList,
				ctrlclient.InNamespace(domain.GetNamespace()),
				ctrlclient.MatchingFields{basetypes.CacheKeyRefDomains: util.ObjectKey(r.domainGvk, domain.GetName())},
				ctrlclient.Limit(1),
			); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to list referring tenants: %w", err)
			}
		} else {
			if err := r.cache.List(ctx, applicationVersionList,
				ctrlclient.MatchingFields{basetypes.CacheKeyRefDomains: util.ObjectKey(r.domainGvk, domain.GetName())},
				ctrlclient.Limit(1),
			); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to list referring application versions: %w", err)
			}
			if err := r.cache.List(ctx, tenantList,
				ctrlclient.MatchingFields{basetypes.CacheKeyRefDomains: util.ObjectKey(r.domainGvk, domain.GetName())},
				ctrlclient.Limit(1),
			); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to list referring tenants: %w", err)
			}
		}
		applicationVersions, err := util.ExtractList[V](applicationVersionList)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to extract application versions from list: %w", err)
		}
		tenants, err := util.ExtractList[T](tenantList)
		if err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to extract tenants from list: %w", err)
		}
		if len(applicationVersions)+len(tenants) > 0 {
			xdomain.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeletionBlocked, "Deletion blocked because at least one reference exists")
			return ctrl.Result{RequeueAfter: requeueIntervalWhenDeletionBlocked}, nil
		}

		if xdomain.Status.AddCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeletingDependents, "Waiting for dependents to be gone") {
			xdomain.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting xxx")
			return ctrl.Result{RequeueAfter: immediately}, nil
		}
		switch xdomain.Status.GetCondition(ConditionDeleting).Reason {
		case DeletingReasonDeletingDependents:
			if ok, err := r.dependentsReconciler.Delete(ctx, inventory, ownerId); err != nil {
				return ctrl.Result{}, fmt.Errorf("failed to delete dependents: %w", err)
			} else if !ok {
				xdomain.Status.SetCondition(ConditionReady, metav1.ConditionFalse, ReadyReasonDeleting, "Deleting dependents")
				return ctrl.Result{RequeueAfter: r.backoffs[ConditionDeleting].Next(request, domainDigest, DeletingReasonDeletingDependents)}, nil
			}
			xdomain.Status.SetCondition(ConditionDeleting, metav1.ConditionTrue, DeletingReasonDeleted, "Deletion completed")
			return ctrl.Result{RequeueAfter: immediately}, nil
		case DeletingReasonDeleted:
			if ctrlcontrollerutil.RemoveFinalizer(domain, r.finalizer) {
				if err := r.client.Update(ctx, domain); err != nil {
					return ctrl.Result{}, fmt.Errorf("failed to update finalizers: %w", err)
				}
				skipStatusUpdate = true
			}
		}
		return ctrl.Result{}, nil
	}
}

func (r *reconcilerImpl[A, V, T, D]) SetupWithManagerAndBuilder(mgr ctrl.Manager, blder *ctrl.Builder) error {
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
	d := util.New[D]()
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
	if gvk, err := ctrlapiutil.GVKForObject(d, clnt.Scheme()); err == nil {
		r.domainGvk = gvk
	} else {
		return fmt.Errorf("failed to get GVK for xxx: %w", err)
	}

	// TODO: xxx: fail already here if provided type does not match given namespace/cluster scope

	for indexKey, indexFunc := range r.fieldIndices {
		if err := cache.IndexField(context.TODO(), d, indexKey, indexFunc); err != nil {
			return fmt.Errorf("failed to setup field index %s: %w", indexKey, err)
		}
	}
	r.cache = cache

	return blder.
		For(d, ctrlbuilder.WithPredicates(ctrlpredicate.Or(
			ctrlpredicate.AnnotationChangedPredicate{},
			ctrlpredicate.GenerationChangedPredicate{},
			predicate.ObservedGenerationZeroPredicate[A]{},
		))).
		// Watches(v, ctrlhandler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object ctrlclient.Object) []ctrl.Request {
		// 	xobject := facade.New[applicationReferrer, coretypes.Status](object)
		// 	return []ctrl.Request{{NamespacedName: apitypes.NamespacedName{
		// 		Namespace: xobject.GetNamespace(),
		// 		Name:      xobject.Spec.GetApplicationName(),
		// 	}}}
		// }), ctrlbuilder.WithPredicates(
		// 	// TODO: or use something like ConditionReadyPredicate (or just ReadyPredicate)
		// 	predicate.ConditionChangedPredicate[V]{},
		// )).
		// Watches(t, ctrlhandler.EnqueueRequestsFromMapFunc(func(ctx context.Context, object ctrlclient.Object) []ctrl.Request {
		// 	xobject := facade.New[applicationReferrer, coretypes.Status](object)
		// 	return []ctrl.Request{{NamespacedName: apitypes.NamespacedName{
		// 		Namespace: xobject.GetNamespace(),
		// 		Name:      xobject.Spec.GetApplicationName(),
		// 	}}}
		// }), ctrlbuilder.WithPredicates(
		// 	// TODO: or use something like ConditionReadyPredicate (or just ReadyPredicate)
		// 	predicate.ConditionChangedPredicate[T]{},
		// )).
		Named(r.name).
		Complete(r)
}

func (r *reconcilerImpl[A, V, T, D]) SetupWithManagerAndOptions(mgr ctrl.Manager, options ctrlcontroller.Options) error {
	return r.SetupWithManagerAndBuilder(mgr,
		ctrl.NewControllerManagedBy(mgr).Named(r.name).WithOptions(options),
	)
}

func (r *reconcilerImpl[A, V, T, D]) SetupWithManager(mgr ctrl.Manager) error {
	return r.SetupWithManagerAndOptions(mgr,
		ctrlcontroller.Options{
			MaxConcurrentReconciles: 5,
		},
	)
}
