package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type DomainFacade struct {
	facade.Facade[basetypes.DomainSpec, basetypes.DomainStatus]
}

func Domain(obj ctrlclient.Object) DomainFacade {
	return DomainFacade{
		Facade: facade.New[basetypes.DomainSpec, basetypes.DomainStatus](obj),
	}
}
