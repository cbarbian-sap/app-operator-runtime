package generic

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersionFacade struct {
	facade.Facade[generictypes.ApplicationVersionSpec, generictypes.ApplicationVersionStatus]
}

func ApplicationVersion(obj ctrlclient.Object) ApplicationVersionFacade {
	return ApplicationVersionFacade{
		Facade: facade.New[generictypes.ApplicationVersionSpec, generictypes.ApplicationVersionStatus](obj),
	}
}
