package tenantoperation

import (
	basetenantoperation "github.com/sap/app-operator-runtime/pkg/base/tenantoperation"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, O btptypes.TenantOperation](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.TenantOperationGenerator[A, V, T, O],
) btptypes.TenantOperationReconciler[A, V, T, O] {
	return basetenantoperation.NewReconciler[A, V, T, O](name, config, schemeBuilder, dependentsGenerator)
}
