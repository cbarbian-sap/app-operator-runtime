package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantFacade struct {
	facade.Facade[basetypes.TenantSpec, basetypes.TenantStatus]
}

func Tenant(obj ctrlclient.Object) TenantFacade {
	return TenantFacade{
		Facade: facade.New[basetypes.TenantSpec, basetypes.TenantStatus](obj),
	}
}
