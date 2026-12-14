package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type Application interface {
	ZZZBaseApplication()
	coretypes.Application
}

type ApplicationSpec interface {
	ZZZBaseApplicationSpec()
	coretypes.ApplicationSpec
	GetResources() *ResourceTemplate
}

type ApplicationStatus interface {
	ZZZBaseApplicationStatus()
	coretypes.ApplicationStatus
}

type ApplicationReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	coretypes.ApplicationReconciler[A, V, T]
}

type ApplicationGenerator[A Application] interface {
	coretypes.ApplicationGenerator[A]
}
