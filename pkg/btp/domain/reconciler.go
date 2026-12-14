package domain

import (
	basedomain "github.com/sap/app-operator-runtime/pkg/base/domain"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
)

func NewClusterReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, D btptypes.Domain](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.DomainGenerator[D],
	systemNamespace string,
) btptypes.DomainReconciler[A, V, T, D] {
	return basedomain.NewClusterReconciler[A, V, T, D](name, config, schemeBuilder, dependentsGenerator, systemNamespace)
}

func NewNamespacedReconciler[A btptypes.Application, V btptypes.ApplicationVersion, T btptypes.Tenant, D btptypes.Domain](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	dependentsGenerator btptypes.DomainGenerator[D],
) btptypes.DomainReconciler[A, V, T, D] {
	return basedomain.NewNamespacedReconciler[A, V, T, D](name, config, schemeBuilder, dependentsGenerator)
}
