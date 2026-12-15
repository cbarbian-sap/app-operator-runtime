package application

import (
	baseapplication "github.com/sap/app-operator-runtime/pkg/base/application"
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
	dependentsGenerator btptypes.ApplicationGenerator[A],
) btptypes.ApplicationReconciler[A, V, T] {
	return baseapplication.NewReconciler[A, V, T, W](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
