package types

import (
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Application interface {
	ctrlclient.Object
}

type ApplicationSpec interface {
}

type ApplicationStatus interface {
	Status
	GetCurrentApplicationVersion() *Version
	SetCurrentApplicationVersion(version *Version)
	GetNextApplicationVersion() *Version
	SetNextApplicationVersion(version *Version)
}

type ApplicationGenerator[A Application] interface {
	Generate(application A) ([]ctrlclient.Object, error)
}
