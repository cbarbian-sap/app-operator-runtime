package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantOperationSpec struct {
	core.TenantOperationSpec `json:",inline"`
}

var _ basetypes.TenantOperationSpec = &TenantOperationSpec{}

type TenantOperationStatus struct {
	core.TenantOperationStatus `json:",inline"`
}

var _ basetypes.TenantOperationStatus = &TenantOperationStatus{}
