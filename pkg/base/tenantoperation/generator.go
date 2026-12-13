package tenantoperation

import (
	"fmt"
	"slices"
	"strings"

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

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, W basetypes.Workload] struct {
}

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion, T basetypes.Tenant, O basetypes.TenantOperation, W basetypes.Workload]() coretypes.TenantOperationGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O, W]{}
}

func (g *generatorImpl[A, V, T, O, W]) Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error) {
	if !tenantOperation.GetDeletionTimestamp().IsZero() {
		panic("tenant operation generator must not be called for deleted tenant operations")
	}

	// xapplication := basefacade.Application(application)
	xapplicationVersion := basefacade.ApplicationVersion[W](applicationVersion)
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
			// TODO: review keys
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

	if tenantEvents := xapplicationVersion.Spec.GetTenantEvents(); tenantEvents != nil {
		for _, event := range xtenantOperation.Spec.GetEvents() {
			var jobRefs []basetypes.TenantJobReference
			switch event {
			case coretypes.EventCreate:
				jobRefs = tenantEvents.Create
			case coretypes.EventUpgrade:
				jobRefs = tenantEvents.Upgrade
			case coretypes.EventUpdate:
				jobRefs = tenantEvents.Update
			case coretypes.EventDelete:
				jobRefs = tenantEvents.Delete
			default:
				panic(fmt.Sprintf("unsupported event: %s", event))
			}

			for _, jobRef := range jobRefs {
				var workload W
				if i := slices.IndexFunc(xapplicationVersion.Spec.GetWorkloads(), func(w W) bool {
					return w.GetName() == jobRef.WorkloadName
				}); i >= 0 {
					workload = xapplicationVersion.Spec.GetWorkloads()[i]
				} else {
					return nil, fmt.Errorf("workload %s not found for event %s", jobRef.WorkloadName, event)
				}
				workloadType := workload.GetType()
				workloadName := workload.GetName()
				workloadTemplate := workload.GetTemplate()
				workloadJob := workload.GetJob()

				if workloadType != basetypes.WorkloadTypeTenantJob {
					return nil, fmt.Errorf("workload %s is not a tenant job workload", jobRef.WorkloadName)
				}

				if workloadTemplate != "" {
					objs, err := template.Render(workloadTemplate, map[string]interface{}{
						// TODO: review keys
						"application":        unstructuredApplication,
						"applicationVersion": unstructuredApplicationVersion,
						"tenant":             unstructuredTenant,
						"tenantOperation":    unstructuredTenantOperation,
						"event":              event,
						"workloadName":       workloadName,
					})
					if err != nil {
						return nil, fmt.Errorf("failed to render template for tenant job %s: %w", workloadName, err)
					}
					objects = append(objects, objs...)
				}

				if workloadJob != nil {
					// TODO: xxx: validate job type
					job := batchv1.Job{
						ObjectMeta: metav1.ObjectMeta{
							Namespace: tenantOperation.GetNamespace(),
							Name:      fmt.Sprintf("%s-%s-%s", xtenantOperation.Spec.GetTenantName(), strings.ToLower(event), strings.ToLower(workloadName)),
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
											Name:  fmt.Sprintf("%s-%s", strings.ToLower(event), strings.ToLower(workloadName)),
											Image: workloadJob.Image,
											Env: append(workloadJob.Env, []corev1.EnvVar{
												{Name: "APP_OP_NAMESPACE", Value: tenantOperation.GetNamespace()},
												{Name: "APP_OP_APPLICATION_VERSION_NAME", Value: xtenantOperation.Spec.GetApplicationVersionName()},
												{Name: "APP_OP_TENANT_NAME", Value: xtenantOperation.Spec.GetTenantName()},
												{Name: "APP_OP_EVENT", Value: strings.ToLower(event)},
											}...),
											Command: workloadJob.Command,
											Args:    workloadJob.Args,
										},
									},
									ServiceAccountName: workloadJob.ServiceAccountName,
								},
							},
						},
					}
					objects = append(objects, &job)
				}
			}
		}
	}

	return objects, nil
}
