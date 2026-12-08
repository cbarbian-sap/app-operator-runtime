package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Application interface {
	ctrlclient.Object
}

type ApplicationSpec interface {
	basetypes.ApplicationSpec
}

type ApplicationStatus interface {
	basetypes.ApplicationStatus
}
