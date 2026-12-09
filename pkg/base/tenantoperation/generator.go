package tenant

import (
	"fmt"
	"slices"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/template"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation] struct {
}

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation]() coretypes.TenantOperationGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O]{}
}

func (g *generatorImpl[A, V, T, O]) Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error) {
	if !tenantOperation.GetDeletionTimestamp().IsZero() {
		panic("tenant operation generator must not be called for deleted tenant operations")
	}

	// xapplication := basefacade.Application(application)
	xapplicationVersion := basefacade.ApplicationVersion(applicationVersion)
	// xtenant := basefacade.Tenant(tenant)
	xtenantOperation := basefacade.TenantOperation(tenantOperation)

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
	unstructuredTenantOperation, err := runtime.DefaultUnstructuredConverter.ToUnstructured(tenantOperation)
	if err != nil {
		return nil, fmt.Errorf("failed to convert tenant operation to unstructured: %w", err)
	}

	var objects []ctrlclient.Object

	// TODO: would it be nicer to use generateName for generated job objects (currently not support by componnet-operator-runtime);
	// that way, we would be able to orphan them on deletion (and garbage collect them asynchronously), without the risk of name collisions
	// in case the jobs gets recreated with the same name before the garbage collection occurs

	// TOOD: allow to run jobs in parallel if desired
	// TODO: how to implement ContinueOnFailure?

	if resources := xtenantOperation.Spec.GetResources(); resources != nil && resources.Template != "" {
		objs, err := template.Render(resources.Template, map[string]interface{}{
			"application":        unstructuredApplication,
			"applicationVersion": unstructuredApplicationVersion,
			"tenant":             unstructuredTenant,
			"tenantOperation":    unstructuredTenantOperation,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to render resources template: %w", err)
		}
		objects = append(objects, objs...)
	}

	for _, operation := range xapplicationVersion.Spec.GetTenantOperations() {
		if slices.IndexFunc(operation.Events, func(e string) bool {
			return slices.IndexFunc(xtenantOperation.Spec.GetEvents(), func(f string) bool {
				return f == e
			}) >= 0
		}) < 0 {
			continue
		}
		// TODO: xxx: handle anntations/labels/continueOnFailure
		if operation.Template != "" {
			objs, err := template.Render(operation.Template, map[string]interface{}{
				"application":        unstructuredApplication,
				"applicationVersion": unstructuredApplicationVersion,
				"tenant":             unstructuredTenant,
				"tenantOperation":    unstructuredTenantOperation,
				"operation":          operation.Name,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to render template for tenant operation %s: %w", operation.Name, err)
			}
			objects = append(objects, objs...)
		}
		if operation.Job != nil {
			job := batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: tenantOperation.GetNamespace(),
					Name:      fmt.Sprintf("%s-%s", tenantOperation.GetName(), operation.Name),
				},
				Spec: batchv1.JobSpec{
					// TODO: make configurable
					ActiveDeadlineSeconds: new(int64(3600)),
					// TODO: make configurable
					BackoffLimit: new(int32(3)),
					Template: corev1.PodTemplateSpec{
						Spec: corev1.PodSpec{
							RestartPolicy: corev1.RestartPolicyNever,
							Containers: []corev1.Container{
								{
									Name:    "operation",
									Image:   operation.Job.Image,
									Command: operation.Job.Command,
									Args:    operation.Job.Args,
								},
							},
						},
					},
				},
			}
			objects = append(objects, &job)
		}
	}

	return objects, nil
}
