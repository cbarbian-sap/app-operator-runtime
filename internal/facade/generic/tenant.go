package generic

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantFacade struct {
	facade.Facade[generictypes.TenantSpec, generictypes.TenantStatus]
}

func Tenant(obj ctrlclient.Object) TenantFacade {
	return TenantFacade{
		Facade: facade.New[generictypes.TenantSpec, generictypes.TenantStatus](obj),
	}
}
