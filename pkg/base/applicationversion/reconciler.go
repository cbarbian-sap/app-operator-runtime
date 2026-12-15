package applicationversion

import (
	"fmt"
	"maps"
	"strings"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/util"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coreapplicationversion "github.com/sap/app-operator-runtime/pkg/core/applicationversion"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	ctrlcacheapi "sigs.k8s.io/controller-runtime/pkg/cache/cacheapi"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewReconciler[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, W basetypes.Workload](
	name string,
	config *rest.Config,
	schemeBuilder *runtime.SchemeBuilder,
	fieldIndices map[string]ctrlcacheapi.IndexerFunc,
	dependentsGenerator basetypes.ApplicationVersionGenerator[A, V],
) basetypes.ApplicationVersionReconciler[A, V, T] {
	fieldIndices = maps.Clone(fieldIndices)
	if fieldIndices == nil {
		fieldIndices = make(map[string]ctrlcacheapi.IndexerFunc)
	}
	fieldIndices[basetypes.CacheKeyRefDomains] = func(obj ctrlclient.Object) []string {
		var values []string
		xapplicationVersion := basefacade.ApplicationVersion[W](obj)
		for _, exposure := range xapplicationVersion.Spec.GetServiceExposures() {
			for _, domainRef := range exposure.DomainRefs {
				gvk := schema.GroupVersionKind{Kind: domainRef.Kind}
				if i := strings.Index(domainRef.APIVersion, "/"); i < 0 {
					gvk.Group = ""
					gvk.Version = domainRef.APIVersion
				} else {
					gvk.Group = domainRef.APIVersion[:i]
					gvk.Version = domainRef.APIVersion[i+1:]
				}
				values = append(values, util.ObjectKey(gvk, domainRef.Name))
			}
		}
		for _, exposure := range xapplicationVersion.Spec.GetTenantExposures() {
			for _, domainRef := range exposure.DomainRefs {
				if i := strings.Index(domainRef.APIVersion, "/"); i < 0 {
					values = append(values, fmt.Sprintf("%s:%s:%s", "", domainRef.Kind, domainRef.Name))
				} else {
					values = append(values, fmt.Sprintf("%s:%s:%s", domainRef.APIVersion[:i], domainRef.Kind, domainRef.Name))
				}
			}
		}
		return values
	}
	return coreapplicationversion.NewReconciler[A, V, T](name, config, schemeBuilder, fieldIndices, dependentsGenerator)
}
