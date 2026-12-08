package application

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application] struct {
}

func NewGenerator[A generictypes.Application]() basetypes.ApplicationGenerator[A] {
	return &generatorImpl[A]{}
}

func (g *generatorImpl[A]) Generate(application A) ([]ctrlclient.Object, error) {
	if !application.GetDeletionTimestamp().IsZero() {
		panic("application generator must not be called for deleted applications")
	}

	// xapplication := genericfacade.Application(application)

	var objects []ctrlclient.Object

	// note: Application currently has no dependents

	return objects, nil
}
