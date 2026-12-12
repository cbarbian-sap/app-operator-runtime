package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Application interface {
	ctrlclient.Object
}

type ApplicationSpec interface {
	coretypes.ApplicationSpec
	GetResources() *ResourceTemplate
}

type ApplicationStatus interface {
	coretypes.ApplicationStatus
}
