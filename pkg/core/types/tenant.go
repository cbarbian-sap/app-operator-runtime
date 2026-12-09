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
	GetRevision() int64
	SetRevision(revision int64)
	GetEvents() []string
	SetEvents(events []string)
}

const (
	// TODO: xxx: rename to something more meaningful (e.g. TenantChanged or ...)
	EventConfigChanged             = "ConfigChanged"
	EventApplicationVersionChanged = "ApplicationVersionChanged"
	EventDeleted                   = "Deleted"
)

type TenantGenerator[A Application, V ApplicationVersion, T Tenant, O TenantOperation] interface {
	Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error)
}
