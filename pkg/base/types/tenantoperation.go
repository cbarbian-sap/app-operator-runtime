package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperation interface {
	ctrlclient.Object
}

type TenantOperationSpec interface {
	GetResources() *ResourceTemplate
	coretypes.TenantOperationSpec
}

type TenantOperationStatus interface {
	coretypes.TenantOperationStatus
}
