package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperation interface {
	ZZZCoreTenantOperation()
	ctrlclient.Object
}

type TenantOperationSpec interface {
	ZZZCoreTenantOperationSpec()
	GetTenantName() string
	SetTenantName(name string)
	GetApplicationVersionName() string
	SetApplicationVersionName(name string)
	GetEvents() []string
	SetEvents(events []string)
}

type TenantOperationStatus interface {
	ZZZCoreTenantOperationStatus()
	Status
}

type TenantOperationReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Reconciler
}

type TenantOperationGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error)
}
