package generic

import (
	"github.com/sap/app-operator-runtime/api/base"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
)

type TenantOperationSpec struct {
	base.TenantOperationSpec `json:",inline"`
}

var _ generictypes.TenantOperationSpec = &TenantOperationSpec{}

type TenantOperationStatus struct {
	base.TenantOperationStatus `json:",inline"`
}

var _ generictypes.TenantOperationStatus = &TenantOperationStatus{}
