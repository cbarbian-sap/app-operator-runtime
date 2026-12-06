package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Tenant interface {
	ctrlclient.Object
}

type TenantSpec interface {
	GetApplicationName() string
	GetApplicationVersionName() string
}

type TenantStatus interface {
	Status
	GetCurrentApplicationVersion() *Version
	SetCurrentApplicationVersion(version *Version)
	GetProcessingApplicationVersion() *Version
	SetProcessingApplicationVersion(version *Version)
	GetNextApplicationVersion() *Version
	SetNextApplicationVersion(version *Version)
}

type TenantGenerator[A Application, V ApplicationVersion, T Tenant] interface {
	Generate(application A, applicationVersions map[string]V, tenant T) ([]ctrlclient.Object, error)
}
