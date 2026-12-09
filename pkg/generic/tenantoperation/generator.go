package tenant

import (
	"fmt"
	"slices"

	genericfacade "github.com/sap/app-operator-runtime/internal/facade/generic"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation] struct {
}

func NewGenerator[A generictypes.Application, V generictypes.ApplicationVersion, T generictypes.Tenant, O generictypes.TenantOperation]() basetypes.TenantOperationGenerator[A, V, T, O] {
	return &generatorImpl[A, V, T, O]{}
}

func (g *generatorImpl[A, V, T, O]) Generate(application A, applicationVersion V, tenant T, tenantOperation O) ([]ctrlclient.Object, error) {
	if !tenantOperation.GetDeletionTimestamp().IsZero() {
		panic("tenant operation generator must not be called for deleted tenant operations")
	}

	// xapplication := genericfacade.Application(application)
	xapplicationVersion := genericfacade.ApplicationVersion(applicationVersion)
	// xtenant := genericfacade.Tenant(tenant)
	xtenantOperation := genericfacade.TenantOperation(tenantOperation)

	var objects []ctrlclient.Object

	// TODO: would it be nicer to use generateName for generated job objects (currently not support by componnet-operator-runtime);
	// that way, we would be able to orphan them on deletion (and garbage collect them asynchronously), without the risk of name collisions
	// in case the jobs gets recreated with the same name before the garbage collection occurs

	// TOOD: allow to run jobs in parallel if desired
	// TODO: how to implement ContinueOnFailure?

	for _, operation := range xapplicationVersion.Spec.GetTenantOperations() {
		if slices.IndexFunc(operation.Events, func(e string) bool {
			return slices.IndexFunc(xtenantOperation.Spec.GetEvents(), func(f string) bool {
				return f == e
			}) >= 0
		}) < 0 {
			continue
		}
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

	xxx: tenantoperaetion should enqueue tenant

	return objects, nil
}
