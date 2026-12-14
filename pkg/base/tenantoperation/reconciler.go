package tenantoperation

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretenantoperation "github.com/sap/app-operator-runtime/pkg/core/tenantoperation"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator basetypes.TenantOperationGenerator[A, V, T, O],
) basetypes.TenantOperationReconciler[A, V, T, O] {
	return coretenantoperation.NewReconciler[A, V, T, O](name, config, schemeBuilder, dependentsGenerator)
}
