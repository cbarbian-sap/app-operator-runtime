package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type Application interface {
	ZZZBtpApplication()
	basetypes.Application
}

type ApplicationSpec interface {
	ZZZBtpApplicationSpec()
	basetypes.ApplicationSpec
}

type ApplicationStatus interface {
	ZZZBtpApplicationStatus()
	basetypes.ApplicationStatus
}

type ApplicationReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	basetypes.ApplicationReconciler[A, V, T]
}

type ApplicationGenerator[A Application] interface {
	basetypes.ApplicationGenerator[A]
}
