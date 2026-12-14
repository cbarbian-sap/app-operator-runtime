package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ZZZTenant struct {
	base.ZZZTenant `json:",inline"`
}

func (t *ZZZTenant) ZZZBtpTenant() {}

type TenantSpec struct {
	base.TenantSpec `json:",inline"`
}

var _ btptypes.TenantSpec = &TenantSpec{}

func (s *TenantSpec) ZZZBtpTenantSpec() {}

type TenantStatus struct {
	base.TenantStatus `json:",inline"`
}

var _ btptypes.TenantStatus = &TenantStatus{}

func (s *TenantStatus) ZZZBtpTenantStatus() {}
