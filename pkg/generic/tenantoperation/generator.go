package tenant

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation] struct {
}

func NewGenerator[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation]() basetypes.TenantOperationGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O]{}
}

func (g *generatorImpl[A, V, T, O]) Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error) {
	if !tenantOperation.GetDeletionTimestamp().IsZero() {
		panic("tenant operation generator must not be called for deleted tenant operations")
	}

	// xapplication := genericfacade.Application(application)
	// xapplicationVersion := genericfacade.ApplicationVersion(applicationVersion)
	// xtenant := genericfacade.Tenant(tenant)
	// xtenantOperation := genericfacade.TenantOperation(tenantOperation)

	var objects []ctrlclient.Object

	// TODO: xxx: implement

	return objects, nil
}
