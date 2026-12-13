package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Tenant interface {
	ctrlclient.Object
}

type TenantSpec interface {
	basetypes.TenantSpec
}

type TenantStatus interface {
	basetypes.TenantStatus
}
