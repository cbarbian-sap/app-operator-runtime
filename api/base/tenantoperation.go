package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantOperationSpec struct {
	core.TenantOperationSpec `json:",inline"`
	Resources                *basetypes.ResourceTemplate `json:"resources,omitempty"`
}

var _ basetypes.TenantOperationSpec = &TenantOperationSpec{}

func (t *TenantOperationSpec) GetResources() *basetypes.ResourceTemplate {
	return t.Resources
}

type TenantOperationStatus struct {
	core.TenantOperationStatus `json:",inline"`
}

var _ basetypes.TenantOperationStatus = &TenantOperationStatus{}
