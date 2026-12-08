package tenant

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant] struct {
}

func NewGenerator[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant]() basetypes.TenantGenerator[A, V, T] {
	return &generatorImpl[A, V, T]{}
}

func (g *generatorImpl[A, V, T]) Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error) {
	// xapplication := genericfacade.Application(application)
	// xapplicationVersion := genericfacade.ApplicationVersion(applicationVersion)
	// xtenant := genericfacade.Tenant(tenant)

	var objects []ctrlclient.Object

	// TODO: xxx: implement

	return objects, nil
}
