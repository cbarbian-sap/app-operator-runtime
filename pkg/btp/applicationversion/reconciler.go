package applicationversion

import (
	baseapplicationversion "github.com/sap/app-operator-runtime/pkg/base/applicationversion"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.ApplicationVersionGenerator[A, V],
) btptypes.ApplicationVersionReconciler[A, V, T] {
	return baseapplicationversion.NewReconciler[A, V, T](name, config, schemeBuilder, dependentsGenerator)
}
