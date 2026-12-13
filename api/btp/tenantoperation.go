package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	"github.com/sap/app-operator-runtime/api/core"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type TenantOperationSpec struct {
	base.TenantOperationSpec `json:",inline"`
}

var _ btptypes.TenantOperationSpec = &TenantOperationSpec{}

type TenantOperationStatus struct {
	core.TenantOperationStatus `json:",inline"`
}

var _ btptypes.TenantOperationStatus = &TenantOperationStatus{}
