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
	// TODO: xxx: use a constant for .refs.domains
	fieldIndices[".refs.domains"] = func(obj ctrlclient.Object) []string {
		var values []string
		// TODO: xxx: implement
		// xtenant := basefacade.Tenant(obj)
		// for _, exposure := range xtenant.Spec.GetTenantExposures() {
		// 	for _, domainRef := range exposure.DomainRefs {
		// 		if i := strings.Index(domainRef.APIVersion, "/"); i < 0 {
		// 			values = append(values, fmt.Sprintf("%s:%s:%s", "", domainRef.Kind, domainRef.Name))
		// 		} else {
		// 			values = append(values, fmt.Sprintf("%s:%s:%s", domainRef.APIVersion[:i], domainRef.Kind, domainRef.Name))
		// 		}
		// 	}
		// }
		return values
	}
	return coretenant.NewReconciler[A, V, T, O](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
