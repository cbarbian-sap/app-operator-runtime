package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersionFacade struct {
	facade.Facade[basetypes.ApplicationVersionSpec, basetypes.ApplicationVersionStatus]
}

func ApplicationVersion(obj ctrlclient.Object) ApplicationVersionFacade {
	return ApplicationVersionFacade{
		Facade: facade.New[basetypes.ApplicationVersionSpec, basetypes.ApplicationVersionStatus](obj),
	}
}
