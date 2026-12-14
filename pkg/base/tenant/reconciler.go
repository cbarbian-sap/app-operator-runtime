package tenant

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretenant "github.com/sap/app-operator-runtime/pkg/core/tenant"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator basetypes.TenantGenerator[A, V, T, O],
) basetypes.TenantReconciler[A, V, T, O] {
	return coretenant.NewReconciler[A, V, T, O](name, config, schemeBuilder, dependentsGenerator)
}
