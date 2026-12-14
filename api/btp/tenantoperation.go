package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ZZZTenantOperation struct {
	base.ZZZTenantOperation `json:",inline"`
}

func (o *ZZZTenantOperation) ZZZBtpTenantOperation() {}

type TenantOperationSpec struct {
	base.TenantOperationSpec `json:",inline"`
}

var _ btptypes.TenantOperationSpec = &TenantOperationSpec{}

func (s *TenantOperationSpec) ZZZBtpTenantOperationSpec() {}

type TenantOperationStatus struct {
	base.TenantOperationStatus `json:",inline"`
}

func (s *TenantOperationStatus) ZZZBtpTenantOperationStatus() {}

var _ btptypes.TenantOperationStatus = &TenantOperationStatus{}
