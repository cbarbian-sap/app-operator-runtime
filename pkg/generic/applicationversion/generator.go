package applicationversion

import (
	"fmt"

	genericfacade "github.com/sap/app-operator-runtime/internal/facade/generic"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application, V generictypes.ApplicationVersion] struct {
}

func NewGenerator[A generictypes.Application, V generictypes.ApplicationVersion]() basetypes.ApplicationVersionGenerator[A, V] {
	return &generatorImpl[A, V]{}
}

func (g *generatorImpl[A, V]) Generate(application A, applicationVersion V) ([]ctrlclient.Object, error) {
	if !applicationVersion.GetDeletionTimestamp().IsZero() {
		panic("application version generator must not be called for deleted application versions")
	}

	// xapplication := genericfacade.Application(application)
	xapplicationVersion := genericfacade.ApplicationVersion(applicationVersion)

	var objects []ctrlclient.Object

	for _, workload := range xapplicationVersion.Spec.GetWorkloads() {
		if workload.Deployment != nil {
			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: applicationVersion.GetNamespace(),
					Name:      fmt.Sprintf("%s-%s", applicationVersion.GetName(), workload.Name),
				},
				Spec: appsv1.DeploymentSpec{
					Replicas: workload.Deployment.Replicas,
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), workload.Name),
						},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{
								"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), workload.Name),
							},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  workload.Name,
									Image: workload.Deployment.Image,
								},
							},
						},
					},
				},
			}
			objects = append(objects, deployment)
		}
	}

	return objects, nil
}
