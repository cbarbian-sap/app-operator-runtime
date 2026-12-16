package tenant

import (
	"maps"

	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretenant "github.com/sap/app-operator-runtime/pkg/core/tenant"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, W basetypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator basetypes.TenantGenerator[A, V, T, O],
) basetypes.TenantReconciler[A, V, T, O] {
	fieldIndices = maps.Clone(fieldIndices)
	if fieldIndices == nil {
		fieldIndices = make(map[string]ctrlcacheapi.IndexerFunc)
	}
	fieldIndices[basetypes.CacheKeyRefDomains] = func(obj ctrlclient.Object) []string {
		var values []string
		// TODO: xxx: implement
		return values
	}
	return coretenant.NewReconciler[A, V, T, O](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
