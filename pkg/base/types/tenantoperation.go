package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperation interface {
	ctrlclient.Object
}

type TenantOperationSpec interface {
	GetTenantName() string
	GetApplicationVersionName() string
	GetEvents() []string
}

type TenantOperationStatus interface {
	Status
}

type TenantOperationGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error)
}
