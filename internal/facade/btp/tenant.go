package btp

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantFacade struct {
	facade.Facade[btptypes.TenantSpec, btptypes.TenantStatus]
}

func Tenant(obj ctrlclient.Object) TenantFacade {
	return TenantFacade{
		Facade: facade.New[btptypes.TenantSpec, btptypes.TenantStatus](obj),
	}
}
