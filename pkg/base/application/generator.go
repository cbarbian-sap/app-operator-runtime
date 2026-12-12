package application

import (
	"fmt"

	basefacade "github.com/sap/app-operator-runtime/internal/facade/base"
	"github.com/sap/app-operator-runtime/internal/template"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	"k8s.io/apimachinery/pkg/runtime"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A basetypes.Application] struct {
}

func NewGenerator[A basetypes.Application]() coretypes.ApplicationGenerator[A] {
	return &generatorImpl[A]{}
}

func (g *generatorImpl[A]) Generate(application A) ([]ctrlclient.Object, error) {
	if !application.GetDeletionTimestamp().IsZero() {
		panic("application generator must not be called for deleted applications")
	}

	xapplication := basefacade.Application(application)

	unstructuredApplication, err := runtime.DefaultUnstructuredConverter.ToUnstructured(application)
	if err != nil {
		return nil, fmt.Errorf("failed to convert application to unstructured: %w", err)
	}

	var objects []ctrlclient.Object

	if resources := xapplication.Spec.GetResources(); resources != nil && resources.Template != "" {
		objs, err := template.Render(resources.Template, map[string]interface{}{
			// TODO: review keys
			"application": unstructuredApplication,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to render resources template: %w", err)
		}
		objects = append(objects, objs...)
	}

	return objects, nil
}
