package applicationversion

import (
	"fmt"
	"strings"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/template"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewGenerator[A basetypes.Application, V basetypes.ApplicationVersion, W basetypes.Workload]() basetypes.ApplicationVersionGenerator[A, V] {
	return &generatorImpl[A, V, W]{}
}

type generatorImpl[A basetypes.Application, V basetypes.ApplicationVersion, W basetypes.Workload] struct {
}

func (g *generatorImpl[A, V, W]) Generate(application A, applicationVersion V) ([]ctrlclient.Object, error) {
	if !applicationVersion.GetDeletionTimestamp().IsZero() {
		panic("application version generator must not be called for deleted application versions")
	}

	// xapplication := basefacade.Application(application)
	xapplicationVersion := basefacade.ApplicationVersion[W](applicationVersion)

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
		workloadType := workload.GetType()
		workloadName := workload.GetName()
		workloadTemplate := workload.GetTemplate()
		workloadDeployment := workload.GetDeployment()

		if workloadType != basetypes.WorkloadTypeService {
			continue
		}

		// TODO: xxx: handle anntations/labels

		if workloadTemplate != "" {
			objs, err := template.Render(workloadTemplate, map[string]interface{}{
				// TODO: review keys
				"application":        unstructuredApplication,
				"applicationVersion": unstructuredApplicationVersion,
				"workloadName":       workloadName,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to render template for workload %s: %w", workloadName, err)
			}
			objects = append(objects, objs...)
		}

		if workloadDeployment != nil {
			deployment := &appsv1.Deployment{
				ObjectMeta: metav1.ObjectMeta{
					Namespace: applicationVersion.GetNamespace(),
					Name:      fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workloadName)),
				},
				Spec: appsv1.DeploymentSpec{
					Replicas: workloadDeployment.Replicas,
					Selector: &metav1.LabelSelector{
						MatchLabels: map[string]string{
							"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workloadName)),
						},
					},
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{
							Labels: map[string]string{
								"app": fmt.Sprintf("%s-%s", applicationVersion.GetName(), strings.ToLower(workloadName)),
							},
						},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{
									Name:  workloadName,
									Image: workloadDeployment.Image,
								},
							},
						},
					},
				},
			}
			objects = append(objects, deployment)
		}

		for _, serviceExposure := range xapplicationVersion.Spec.GetServiceExposures() {
			for _, domainRef := range serviceExposure.DomainRefs {
				domain := domainRef.Object()
				// TODO: xxx
				fmt.Printf("Using domain reference %T %s/%s\n", domain, domain.GetNamespace(), domain.GetName())
			}
		}
	}

	return objects, nil
}
