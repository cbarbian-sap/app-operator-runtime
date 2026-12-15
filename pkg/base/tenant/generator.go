package tenant

import (
	"fmt"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/template"
	"github.com/sap/app-operator-runtime/internal/util"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, C basetypes.Domain, D basetypes.Domain, W basetypes.Workload]() basetypes.TenantGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O, C, D, W]{}
}

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, C basetypes.Domain, D basetypes.Domain, W basetypes.Workload] struct {
}

func (g *generatorImpl[A, V, T, O, C, D, W]) Generate(application A, applicationVersion V, tenant T) ([]ctrlclient.Object, error) {
	// xapplication := basefacade.Application(application)
	// xapplicationVersion := basefacade.ApplicationVersion[W](applicationVersion)
	xtenant := basefacade.Tenant(tenant)

	unstructuredApplication, err := runtime.DefaultUnstructuredConverter.ToUnstructured(application)
	if err != nil {
		return nil, fmt.Errorf("failed to convert application to unstructured: %w", err)
	}
	unstructuredApplicationVersion, err := runtime.DefaultUnstructuredConverter.ToUnstructured(applicationVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to convert application version to unstructured: %w", err)
	}
	unstructuredTenant, err := runtime.DefaultUnstructuredConverter.ToUnstructured(tenant)
	if err != nil {
		return nil, fmt.Errorf("failed to convert tenant to unstructured: %w", err)
	}

	var objects []ctrlclient.Object

	// TODO: would it be nicer to use generateName for generated tenant operation objects (currently not support by componnet-operator-runtime);
	// that way, we would be able to orphan them on deletion (and garbage collect them asynchronously), without the risk of name collisions
	// in case the operation gets recreated with the same name before the garbage collection occurs

	if tenant.GetDeletionTimestamp().IsZero() {
		if resources := xtenant.Spec.GetResources(); resources != nil && resources.Template != "" {
			objs, err := template.Render(resources.Template, map[string]interface{}{
				// TODO: review keys
				"application":        unstructuredApplication,
				"applicationVersion": unstructuredApplicationVersion,
				"tenant":             unstructuredTenant,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to render resources template: %w", err)
			}
			objects = append(objects, objs...)
		}
		tenantOperation := util.New[O]()
		xtenantOperation := basefacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "apply"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	} else {
		tenantOperation := util.New[O]()
		xtenantOperation := basefacade.TenantOperation(tenantOperation)
		xtenantOperation.SetNamespace(tenant.GetNamespace())
		xtenantOperation.SetName(formatTenantOperationName(tenant.GetName(), xtenant.Status.GetRevision(), "delete"))
		xtenantOperation.Spec.SetTenantName(tenant.GetName())
		xtenantOperation.Spec.SetApplicationVersionName(applicationVersion.GetName())
		xtenantOperation.Spec.SetEvents(xtenant.Status.GetEvents())
		objects = append(objects, tenantOperation)
	}

	return objects, nil
}
