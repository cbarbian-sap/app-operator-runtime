package generic

import (
	"github.com/sap/app-operator-runtime/api/base"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
)

type ApplicationVersionSpec struct {
	base.ApplicationVersionSpec `json:",inline"`
	Workloads                   []generictypes.WorkloadTemplate           `json:"workloads,omitempty"`
	TenantOperations            []generictypes.TenantOperationReference   `json:"tenantOperations,omitempty"`
	ContentDeployments          []generictypes.ContentDeploymentReference `json:"contentDeployments,omitempty"`
}

var _ generictypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (v *ApplicationVersionSpec) GetWorkloads() []generictypes.WorkloadTemplate {
	return v.Workloads
}

func (v *ApplicationVersionSpec) GetTenantOperations() []generictypes.TenantOperationReference {
	return v.TenantOperations
}

func (v *ApplicationVersionSpec) GetContentDeployments() []generictypes.ContentDeploymentReference {
	return v.ContentDeployments
}

type ApplicationVersionStatus struct {
	base.ApplicationVersionStatus `json:",inline"`
}

var _ generictypes.ApplicationVersionStatus = &ApplicationVersionStatus{}
