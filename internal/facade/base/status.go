package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type HavingStatusFacade[Spec any] struct {
	facade.Facade[Spec, basetypes.Status]
}

func HavingStatus[Spec any](obj ctrlclient.Object) HavingStatusFacade[Spec] {
	return HavingStatusFacade[Spec]{
		Facade: facade.New[Spec, basetypes.Status](obj),
	}
}
