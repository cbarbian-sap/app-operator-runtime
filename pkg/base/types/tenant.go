package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Tenant interface {
	ctrlclient.Object
}

type TenantSpec interface {
	GetResources() *ResourceTemplate
	coretypes.TenantSpec
}

type TenantStatus interface {
	coretypes.TenantStatus
}
