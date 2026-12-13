package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	"github.com/sap/app-operator-runtime/api/core"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type TenantSpec struct {
	base.TenantSpec `json:",inline"`
}

var _ btptypes.TenantSpec = &TenantSpec{}

type TenantStatus struct {
	core.TenantStatus `json:",inline"`
}

var _ btptypes.TenantStatus = &TenantStatus{}
