package tenant

import (
	genericfacade "github.com/sap/app-operator-runtime/internal/facade/generic"
	"github.com/sap/app-operator-runtime/internal/util"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation] struct {
}

func NewGenerator[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation]() basetypes.TenantGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O]{}
}

func (g *generatorImpl[A, V, T, O]) Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error) {
	// xapplication := genericfacade.Application(application)
	// xapplicationVersion := genericfacade.ApplicationVersion(applicationVersion)
	xtenant := genericfacade.Tenant(tenant)

	var objects []ctrlclient.Object

	// TODO: would it be nicer to use generateName for generated tenant operation objects (currently not support by componnet-operator-runtime);
	// that way, we would be able to orphan them on deletion (and garbage collect them asynchronously), without the risk of name collisions
	// in case the operation gets recreated with the same name before the garbage collection occurs

	if tenant.GetDeletionTimestamp().IsZero() {
		tenantOperation := util.New[O]()
		xtenantOperation := genericfacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "apply"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	} else {
		tenantOperation := util.New[O]()
		xtenantOperation := genericfacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "delete"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	}

	return objects, nil
}
