package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantOperation interface {
	ZZZBtpTenantOperation()
	basetypes.TenantOperation
}

type TenantOperationSpec interface {
	ZZZBtpTenantOperationSpec()
	basetypes.TenantOperationSpec
}

type TenantOperationStatus interface {
	ZZZBtpTenantOperationStatus()
	basetypes.TenantOperationStatus
}

type TenantOperationReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	basetypes.TenantOperationReconciler[A, V, T, O]
}

type TenantOperationGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	basetypes.TenantOperationGenerator[A, V, T, O]
}
