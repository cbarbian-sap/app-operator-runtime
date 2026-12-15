package tenantoperation

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretenantoperation "github.com/sap/app-operator-runtime/pkg/core/tenantoperation"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, W basetypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator basetypes.TenantOperationGenerator[A, V, T, O],
) basetypes.TenantOperationReconciler[A, V, T, O] {
	return coretenantoperation.NewReconciler[A, V, T, O](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
