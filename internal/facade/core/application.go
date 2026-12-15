package core

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationFacade struct {
	facade.Facade[coretypes.ApplicationSpec, coretypes.ApplicationStatus]
}

func Application(obj ctrlclient.Object) ApplicationFacade {
	return ApplicationFacade{
		Facade: facade.New[coretypes.ApplicationSpec, coretypes.ApplicationStatus](obj),
	}
}
