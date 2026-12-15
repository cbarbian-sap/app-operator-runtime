package applicationversion

import (
	baseapplicationversion "github.com/sap/app-operator-runtime/pkg/base/applicationversion"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
)

func NewReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, W btptypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator btptypes.ApplicationVersionGenerator[A, V],
) btptypes.ApplicationVersionReconciler[A, V, T] {
	return baseapplicationversion.NewReconciler[A, V, T, W](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
