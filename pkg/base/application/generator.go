package application

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A basetypes.Application] struct {
}

func NewGenerator[A basetypes.Application]() coretypes.ApplicationGenerator[A] {
	return &generatorImpl[A]{}
}

func (g *generatorImpl[A]) Generate(application A) ([]ctrlclient.Object, error) {
	if !application.GetDeletionTimestamp().IsZero() {
		panic("application generator must not be called for deleted applications")
	}

	// xapplication := basefacade.Application(application)

	var objects []ctrlclient.Object

	// note: Application currently has no dependents

	return objects, nil
}
