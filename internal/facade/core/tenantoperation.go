package core

import (
	"github.com/sap/app-operator-runtime/internal/facade"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantOperationFacade struct {
	facade.Facade[coretypes.TenantOperationSpec, coretypes.TenantOperationStatus]
}

func TenantOperation(obj ctrlclient.Object) TenantOperationFacade {
	return TenantOperationFacade{
		Facade: facade.New[coretypes.TenantOperationSpec, coretypes.TenantOperationStatus](obj),
	}
}
