package tenant

import (
	basetenant "github.com/sap/app-operator-runtime/pkg/base/tenant"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

func NewGenerator[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, O btptypes.TenantOperation, C btptypes.Domain, D btptypes.Domain, W btptypes.Workload]() btptypes.TenantGenerator[A, V, T, O] {
	return basetenant.NewGenerator[A, V, T, O, C, D, W]()
}
