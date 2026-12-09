package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantSpec struct {
	core.TenantSpec `json:",inline"`
}

var _ basetypes.TenantSpec = &TenantSpec{}

type TenantStatus struct {
	core.TenantStatus `json:",inline"`
}

var _ basetypes.TenantStatus = &TenantStatus{}
