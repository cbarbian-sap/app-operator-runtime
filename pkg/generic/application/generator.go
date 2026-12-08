package application

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type generatorImpl[A generictypes.Application] struct {
}

func NewGenerator[A generictypes.Application]() basetypes.ApplicationGenerator[A] {
	return &generatorImpl[A]{}
}

func (g *generatorImpl[A]) Generate(application A) ([]ctrlclient.Object, error) {
	// xapplication := genericfacade.Application(application)

	var objects []ctrlclient.Object

	// note: Application currently has no dependents

	return objects, nil
}

/*
package generator

import (
	"fmt"
	"strconv"

	"github.com/cbarbian-sap/foo-operator/apis/example.com/v1alpha1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type TenantGenerator struct{}

func (g *TenantGenerator) Generate(application *v1alpha1.Application, applicationVersion *v1alpha1.ApplicationVersion, tenant *v1alpha1.Tenant) ([]ctrlclient.Object, error) {
	var objects []ctrlclient.Object

	tenantOperation := &v1alpha1.TenantOperation{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: tenant.Namespace,
			Name:      fmt.Sprintf("%s-%s-%s", tenant.Name, strconv.FormatInt(tenant.Status.Revision, 36), "test"),
		},
		Spec: v1alpha1.TenantOperationSpec{
			TenantName:             tenant.Name,
			ApplicationVersionName: applicationVersion.Name,
			Events:                 tenant.Status.Events,
		},
	}
	objects = append(objects, tenantOperation)

	return objects, nil
}
*/
