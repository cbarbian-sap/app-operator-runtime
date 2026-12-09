package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantSpec struct {
	core.TenantSpec `json:",inline"`
	Resources       *basetypes.ResourceDetails `json:"resources,omitempty"`
}

var _ basetypes.TenantSpec = &TenantSpec{}

func (t *TenantSpec) GetResources() *basetypes.ResourceDetails {
	return t.Resources
}

type TenantStatus struct {
	core.TenantStatus `json:",inline"`
}

var _ basetypes.TenantStatus = &TenantStatus{}
