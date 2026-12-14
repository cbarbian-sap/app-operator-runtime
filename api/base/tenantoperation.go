package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ZZZTenantOperation struct {
	core.ZZZTenantOperation `json:",inline"`
}

func (o *ZZZTenantOperation) ZZZBaseTenantOperation() {}

type TenantOperationSpec struct {
	core.TenantOperationSpec `json:",inline"`
	Resources                *basetypes.ResourceTemplate `json:"resources,omitempty"`
}

var _ basetypes.TenantOperationSpec = &TenantOperationSpec{}

func (s *TenantOperationSpec) ZZZBaseTenantOperationSpec() {}

func (s *TenantOperationSpec) GetResources() *basetypes.ResourceTemplate {
	return s.Resources
}

type TenantOperationStatus struct {
	core.TenantOperationStatus `json:",inline"`
}

var _ basetypes.TenantOperationStatus = &TenantOperationStatus{}

func (s *TenantOperationStatus) ZZZBaseTenantOperationStatus() {}
