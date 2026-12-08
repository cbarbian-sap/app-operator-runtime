package generic

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationFacade struct {
	facade.Facade[generictypes.ApplicationSpec, generictypes.ApplicationStatus]
}

func Application(obj ctrlclient.Object) ApplicationFacade {
	return ApplicationFacade{
		Facade: facade.New[generictypes.ApplicationSpec, generictypes.ApplicationStatus](obj),
	}
}
