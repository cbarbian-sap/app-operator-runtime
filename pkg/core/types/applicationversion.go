package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ZZZCoreApplicationVersion()
	ctrlclient.Object
}

type ApplicationVersionSpec interface {
	ZZZCoreApplicationVersionSpec()
	GetApplicationName() string
	GetVersion() SemVer
}

type ApplicationVersionStatus interface {
	ZZZCoreApplicationVersionStatus()
	Status
}

type ApplicationVersionReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	Reconciler
}

type ApplicationVersionGenerator[A Application, V ApplicationVersion] interface {
	Generate(application A, applicationVersion V) ([]ctrlclient.Object, error)
}
