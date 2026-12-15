package btp

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperationFacade struct {
	facade.Facade[btptypes.TenantOperationSpec, btptypes.TenantOperationStatus]
}

func TenantOperation(obj ctrlclient.Object) TenantOperationFacade {
	return TenantOperationFacade{
		Facade: facade.New[btptypes.TenantOperationSpec, btptypes.TenantOperationStatus](obj),
	}
}
