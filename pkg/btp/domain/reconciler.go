package domain

import (
	basedomain "github.com/sap/app-operator-runtime/pkg/base/domain"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
)

func NewClusterReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, D btptypes.Domain, W btptypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator btptypes.DomainGenerator[D],
	systemNamespace string,
) btptypes.DomainReconciler[A, V, T, D] {
	return basedomain.NewClusterReconciler[A, V, T, D, W](name, config, schemeBuilder, fieldIndices, dependentsGenerator, systemNamespace)
}

func NewNamespacedReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, D btptypes.Domain, W btptypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator btptypes.DomainGenerator[D],
) btptypes.DomainReconciler[A, V, T, D] {
	return basedomain.NewNamespacedReconciler[A, V, T, D, W](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
