package btp

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersionFacade[W btptypes.Workload] struct {
	facade.Facade[btptypes.ApplicationVersionSpec[W], btptypes.ApplicationVersionStatus]
}

func ApplicationVersion[W btptypes.Workload](obj ctrlclient.Object) ApplicationVersionFacade[W] {
	return ApplicationVersionFacade[W]{
		Facade: facade.New[btptypes.ApplicationVersionSpec[W], btptypes.ApplicationVersionStatus](obj),
	}
}
