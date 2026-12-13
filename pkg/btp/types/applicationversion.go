package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ctrlclient.Object
}

type ApplicationVersionSpec[W Workload] interface {
	basetypes.ApplicationVersionSpec[W]
}

type ApplicationVersionStatus interface {
	basetypes.ApplicationVersionStatus
}

type Workload interface {
	basetypes.Workload
	// TODO: xxx
	GetFoo() string
}
