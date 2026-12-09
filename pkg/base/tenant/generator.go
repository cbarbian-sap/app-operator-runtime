package tenant

import (
	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/util"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation] struct {
}

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation]() coretypes.TenantGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O]{}
}

func (g *generatorImpl[A, V, T, O]) Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error) {
	// xapplication := basefacade.Application(application)
	// xapplicationVersion := basefacade.ApplicationVersion(applicationVersion)
	xtenant := basefacade.Tenant(tenant)

	var objects []ctrlclient.Object

	// TODO: would it be nicer to use generateName for generated tenant operation objects (currently not support by componnet-operator-runtime);
	// that way, we would be able to orphan them on deletion (and garbage collect them asynchronously), without the risk of name collisions
	// in case the operation gets recreated with the same name before the garbage collection occurs

	if tenant.GetDeletionTimestamp().IsZero() {
		tenantOperation := util.New[O]()
		xtenantOperation := basefacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "apply"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	} else {
		tenantOperation := util.New[O]()
		xtenantOperation := basefacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "delete"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	}

	return objects, nil
}
