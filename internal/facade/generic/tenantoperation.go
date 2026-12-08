package generic

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperationFacade struct {
	facade.Facade[generictypes.TenantOperationSpec, generictypes.TenantOperationStatus]
}

func TenantOperation(obj ctrlclient.Object) TenantOperationFacade {
	return TenantOperationFacade{
		Facade: facade.New[generictypes.TenantOperationSpec, generictypes.TenantOperationStatus](obj),
	}
}
