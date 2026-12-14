package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type Tenant interface {
	ZZZBaseTenant()
	coretypes.Tenant
}

type TenantSpec interface {
	ZZZBaseTenantSpec()
	GetResources() *ResourceTemplate
	coretypes.TenantSpec
}

type TenantStatus interface {
	ZZZBaseTenantStatus()
	coretypes.TenantStatus
}

type TenantReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	coretypes.TenantReconciler[A, V, T, O]
}

type TenantGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	coretypes.TenantGenerator[A, V, T, O]
}
