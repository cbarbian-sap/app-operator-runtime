package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ctrlclient.Object
}

type ApplicationVersionSpec interface {
	GetApplicationName() string
	GetVersion() SemVer
}

type ApplicationVersionStatus interface {
	Status
	GetCurrentApplicationVersion() *Version
	SetCurrentApplicationVersion(version *Version)
	GetNextApplicationVersion() *Version
	SetNextApplicationVersion(version *Version)
}

type ApplicationVersionGenerator[A Application, V ApplicationVersion] interface {
	Generate(application A, applicationVersion V) ([]ctrlclient.Object, error)
}
