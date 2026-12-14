package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ZZZTenant struct {
	core.ZZZTenant `json:",inline"`
}

func (t *ZZZTenant) ZZZBaseTenant() {}

type TenantSpec struct {
	core.TenantSpec `json:",inline"`
	Resources       *basetypes.ResourceTemplate `json:"resources,omitempty"`
}

var _ basetypes.TenantSpec = &TenantSpec{}

func (s *TenantSpec) ZZZBaseTenantSpec() {}

func (s *TenantSpec) GetResources() *basetypes.ResourceTemplate {
	return s.Resources
}

type TenantStatus struct {
	core.TenantStatus `json:",inline"`
}

var _ basetypes.TenantStatus = &TenantStatus{}

func (s *TenantStatus) ZZZBaseTenantStatus() {}
