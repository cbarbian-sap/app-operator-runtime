package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type TenantOperation interface {
	ZZZBaseTenantOperation()
	coretypes.TenantOperation
}

type TenantOperationSpec interface {
	ZZZBaseTenantOperationSpec()
	GetResources() *ResourceTemplate
	coretypes.TenantOperationSpec
}

type TenantOperationStatus interface {
	ZZZBaseTenantOperationStatus()
	coretypes.TenantOperationStatus
}

type TenantOperationReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	coretypes.TenantOperationReconciler[A, V, T, O]
}

type TenantOperationGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	coretypes.TenantOperationGenerator[A, V, T, O]
}
