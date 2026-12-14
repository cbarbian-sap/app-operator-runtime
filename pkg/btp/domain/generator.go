package domain

import (
	basedomain "github.com/sap/app-operator-runtime/pkg/base/domain"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

func NewClusterGenerator[D btptypes.Domain]() btptypes.DomainGenerator[D] {
	return basedomain.NewClusterGenerator[D]()
}

func NewNamespacedGenerator[D btptypes.Domain]() btptypes.DomainGenerator[D] {
	return basedomain.NewNamespacedGenerator[D]()
}
