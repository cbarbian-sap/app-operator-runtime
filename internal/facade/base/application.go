package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationFacade struct {
	facade.Facade[basetypes.ApplicationSpec, basetypes.ApplicationStatus]
}

func Application(obj ctrlclient.Object) ApplicationFacade {
	return ApplicationFacade{
		Facade: facade.New[basetypes.ApplicationSpec, basetypes.ApplicationStatus](obj),
	}
}
