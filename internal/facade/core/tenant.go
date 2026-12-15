package core

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantFacade struct {
	facade.Facade[coretypes.TenantSpec, coretypes.TenantStatus]
}

func Tenant(obj ctrlclient.Object) TenantFacade {
	return TenantFacade{
		Facade: facade.New[coretypes.TenantSpec, coretypes.TenantStatus](obj),
	}
}
