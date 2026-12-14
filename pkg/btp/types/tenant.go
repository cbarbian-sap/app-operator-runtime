package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type Tenant interface {
	ZZZBtpTenant()
	basetypes.Tenant
}

type TenantSpec interface {
	ZZZBtpTenantSpec()
	basetypes.TenantSpec
}

type TenantStatus interface {
	ZZZBtpTenantStatus()
	basetypes.TenantStatus
}

type TenantReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	basetypes.TenantReconciler[A, V, T, O]
}

type TenantGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	basetypes.TenantGenerator[A, V, T, O]
}
