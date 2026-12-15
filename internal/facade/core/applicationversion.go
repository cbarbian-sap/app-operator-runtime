package core

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersionFacade struct {
	facade.Facade[coretypes.ApplicationVersionSpec, coretypes.ApplicationVersionStatus]
}

func ApplicationVersion(obj ctrlclient.Object) ApplicationVersionFacade {
	return ApplicationVersionFacade{
		Facade: facade.New[coretypes.ApplicationVersionSpec, coretypes.ApplicationVersionStatus](obj),
	}
}
