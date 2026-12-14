package tenant

import (
	basetenant "github.com/sap/app-operator-runtime/pkg/base/tenant"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, O btptypes.TenantOperation](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.TenantGenerator[A, V, T, O],
) btptypes.TenantReconciler[A, V, T, O] {
	return basetenant.NewReconciler[A, V, T, O](name, config, schemeBuilder, dependentsGenerator)
}
