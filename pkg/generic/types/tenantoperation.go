package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperation interface {
	ctrlclient.Object
}

type TenantOperationSpec interface {
	basetypes.TenantOperationSpec
}

type TenantOperationStatus interface {
	basetypes.TenantOperationStatus
}
