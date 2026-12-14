package application

import (
	baseapplication "github.com/sap/app-operator-runtime/pkg/base/application"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.ApplicationGenerator[A],
) btptypes.ApplicationReconciler[A, V, T] {
	return baseapplication.NewReconciler[A, V, T](name, config, schemeBuilder, dependentsGenerator)
}
