package applicationversion

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coreapplicationversion "github.com/sap/app-operator-runtime/pkg/core/applicationversion"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator basetypes.ApplicationVersionGenerator[A, V],
) basetypes.ApplicationVersionReconciler[A, V, T] {
	return coreapplicationversion.NewReconciler[A, V, T](name, config, schemeBuilder, dependentsGenerator)
}
