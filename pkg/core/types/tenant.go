package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Tenant interface {
	ZZZCoreTenant()
	ctrlclient.Object
}

type TenantSpec interface {
	ZZZCoreTenantSpec()
	GetApplicationName() string
	GetApplicationVersionName() string
}

type TenantStatus interface {
	ZZZCoreTenantStatus()
	Status
	GetCurrentApplicationVersion() *Version
	SetCurrentApplicationVersion(version *Version)
	GetProcessingApplicationVersion() *Version
	SetProcessingApplicationVersion(version *Version)
	GetNextApplicationVersion() *Version
	SetNextApplicationVersion(version *Version)
	GetRevision() int64
	SetRevision(revision int64)
	GetEvents() []string
	SetEvents(events []string)
}

const (
	EventCreate  = "Create"
	EventUpgrade = "Upgrade"
	EventUpdate  = "Update"
	EventDelete  = "Delete"
)

type TenantReconciler[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Reconciler
}

type TenantGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error)
}
