package application

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coreapplication "github.com/sap/app-operator-runtime/pkg/core/application"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator basetypes.ApplicationGenerator[A],
) basetypes.ApplicationReconciler[A, V, T] {
	return coreapplication.NewReconciler[A, V, T](name, config, schemeBuilder, dependentsGenerator)
}
