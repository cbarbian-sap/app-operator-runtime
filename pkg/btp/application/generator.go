package application

import (
	baseapplication "github.com/sap/app-operator-runtime/pkg/base/application"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

func NewGenerator[A btptypes.Application]() coretypes.ApplicationGenerator[A] {
	return baseapplication.NewGenerator[A]()
}
