package tenantoperation

import (
	basetenantoperation "github.com/sap/app-operator-runtime/pkg/base/tenantoperation"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

func NewGenerator[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, O btptypes.TenantOperation, W btptypes.Workload]() coretypes.TenantOperationGenerator[A, V, T, O] {
	return basetenantoperation.NewGenerator[A, V, T, O, W]()
}
