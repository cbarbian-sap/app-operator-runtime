package applicationversion

import (
	"fmt"
	"strings"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/template"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion] struct {
}

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion]() coretypes.ApplicationVersionGenerator[A, V] {
	return &generatorImpl[A, V]{}
}

func (g *generatorImpl[A, V]) Generate(application A, applicationVersion V) ([]ctrlclient.Object, error) {
	if !applicationVersion.GetDeletionTimestamp().IsZero() {
		panic("application version generator must not be called for deleted application versions")
	}

	// xapplication := basefacade.Application(application)
	xapplicationVersion := basefacade.ApplicationVersion(applicationVersion)

	unstructuredApplication, err := runtime.DefaultUnstructuredConverter.ToUnstructured(application)
	if err != nil {
		return nil, fmt.Errorf("failed to convert application to unstructured: %w", err)
	}
	unstructuredApplicationVersion, err := runtime.DefaultUnstructuredConverter.ToUnstructured(applicationVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to convert application version to unstructured: %w", err)
	}

	var objects []ctrlclient.Object

	if resources := xapplicationVersion.Spec.GetResources(); resources != nil && resources.Template != "" {
		objs, err := template.Render(resources.Template, map[string]interface{}{
			// TODO: review keys
			"application":        unstructuredApplication,
			"applicationVersion": unstructuredApplicationVersion,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to render resources template: %w", err)
		}
		objects = append(objects, objs...)
	}

	for _, workload := range xapplicationVersion.Spec.GetWorkloads() {
		if workload.Type != basetypes.WorkloadTypeService {
			continue
		}
		// TODO: xxx: handle anntations/labels
		if workload.Template != "" {
			objs, err := template.Render(workload.Template, map[string]interface{}{
				// TODO: review keys
				"application":        unstructuredApplication,
				"applicationVersion": unstructuredApplicationVersion,
				"workloadName":       workload.Name,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to render template for workload %s: %w", workload.Name, err)
			}
			objects = append(objects, objs...)
		}
		if workload.Deployment != nil {
			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: applicationVersion.GetNamespace(),
					Name:      fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workload.Name)),
				},
				Spec: appsv1.DeploymentSpec{
					Replicas: workload.Deployment.Replicas,
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workload.Name)),
						},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{
								"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workload.Name)),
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
