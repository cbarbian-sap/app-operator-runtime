package generic

import (
	"github.com/sap/app-operator-runtime/api/base"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
)

type TenantSpec struct {
	base.TenantSpec `json:",inline"`
}

var _ generictypes.TenantSpec = &TenantSpec{}

type TenantStatus struct {
	base.TenantStatus `json:",inline"`
}

var _ generictypes.TenantStatus = &TenantStatus{}
