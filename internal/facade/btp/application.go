package btp

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationFacade struct {
	facade.Facade[btptypes.ApplicationSpec, btptypes.ApplicationStatus]
}

func Application(obj ctrlclient.Object) ApplicationFacade {
	return ApplicationFacade{
		Facade: facade.New[btptypes.ApplicationSpec, btptypes.ApplicationStatus](obj),
	}
}
