package tenant

import (
	basetenant "github.com/sap/app-operator-runtime/pkg/base/tenant"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

func NewGenerator[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, O btptypes.TenantOperation]() coretypes.TenantGenerator[A, V, T, O] {
	return basetenant.NewGenerator[A, V, T, O]()
}
