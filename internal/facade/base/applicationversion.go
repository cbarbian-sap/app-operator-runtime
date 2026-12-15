package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersionFacade[W basetypes.Workload] struct {
	facade.Facade[basetypes.ApplicationVersionSpec[W], basetypes.ApplicationVersionStatus]
}

func ApplicationVersion[W basetypes.Workload](obj ctrlclient.Object) ApplicationVersionFacade[W] {
	return ApplicationVersionFacade[W]{
		Facade: facade.New[basetypes.ApplicationVersionSpec[W], basetypes.ApplicationVersionStatus](obj),
	}
}
