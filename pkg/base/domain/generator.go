package domain

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewClusterGenerator[D basetypes.Domain]() basetypes.DomainGenerator[D] {
	return &generatorImpl[D]{}
}

func NewNamespacedGenerator[D basetypes.Domain]() basetypes.DomainGenerator[D] {
	return &generatorImpl[D]{}
}

type generatorImpl[D basetypes.Domain] struct {
}

func (g *generatorImpl[D]) Generate(domain D) ([]ctrlclient.Object, error) {
	return nil, nil
}
