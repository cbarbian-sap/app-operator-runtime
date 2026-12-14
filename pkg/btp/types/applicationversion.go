package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationVersion interface {
	ZZZBtpApplicationVersion()
	basetypes.ApplicationVersion
}

type ApplicationVersionSpec[W Workload] interface {
	ZZZBtpApplicationVersionSpec()
	basetypes.ApplicationVersionSpec[W]
}

type ApplicationVersionStatus interface {
	ZZZBtpApplicationVersionStatus()
	basetypes.ApplicationVersionStatus
}

type Workload interface {
	basetypes.Workload
	// TODO: xxx
	GetFoo() string
}

type ApplicationVersionReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	basetypes.ApplicationVersionReconciler[A, V, T]
}

type ApplicationVersionGenerator[A Application, V ApplicationVersion] interface {
	basetypes.ApplicationVersionGenerator[A, V]
}
