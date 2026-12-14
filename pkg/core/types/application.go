package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Application interface {
	ZZZCoreApplication()
	ctrlclient.Object
}

type ApplicationSpec interface {
	ZZZCoreApplicationSpec()
}

type ApplicationStatus interface {
	ZZZCoreApplicationStatus()
	Status
	GetCurrentApplicationVersion() *Version
	SetCurrentApplicationVersion(version *Version)
	GetNextApplicationVersion() *Version
	SetNextApplicationVersion(version *Version)
}

type ApplicationReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	Reconciler
}

type ApplicationGenerator[A Application] interface {
	Generate(application A) ([]ctrlclient.Object, error)
}
