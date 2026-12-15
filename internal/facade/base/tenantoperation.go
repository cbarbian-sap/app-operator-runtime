package base

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperationFacade struct {
	facade.Facade[basetypes.TenantOperationSpec, basetypes.TenantOperationStatus]
}

func TenantOperation(obj ctrlclient.Object) TenantOperationFacade {
	return TenantOperationFacade{
		Facade: facade.New[basetypes.TenantOperationSpec, basetypes.TenantOperationStatus](obj),
	}
}
