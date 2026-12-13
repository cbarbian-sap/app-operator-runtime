package applicationversion

import (
	"fmt"

	baseapplicationversion "github.com/sap/app-operator-runtime/pkg/base/applicationversion"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

// TODO: xxx: review

type generatorImpl[A btptypes.Application, V btptypes.ApplicationVersion, W btptypes.Workload] struct {
	generator coretypes.ApplicationVersionGenerator[A, V]
}

func NewGenerator[A btptypes.Application, V btptypes.ApplicationVersion, W btptypes.Workload]() coretypes.ApplicationVersionGenerator[A, V] {
	return &generatorImpl[A, V, W]{
		generator: baseapplicationversion.NewGenerator[A, V, W](),
	}
}

func (g *generatorImpl[A, V, W]) Generate(application A, applicationVersion V) ([]ctrlclient.Object, error) {
	if !applicationVersion.GetDeletionTimestamp().IsZero() {
		panic("application version generator must not be called for deleted application versions")
	}

	// xapplication := basefacade.Application(application)
	// xapplicationVersion := btpfacade.ApplicationVersion[W](applicationVersion)

	objects, err := g.generator.Generate(application, applicationVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to generate base application version objects: %w", err)
	}

	return objects, nil
}
