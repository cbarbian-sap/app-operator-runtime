package application

import (
	baseapplication "github.com/sap/app-operator-runtime/pkg/base/application"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

func NewGenerator[A btptypes.Application]() btptypes.ApplicationGenerator[A] {
	return baseapplication.NewGenerator[A]()
}
