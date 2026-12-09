package generic

import (
	"github.com/sap/app-operator-runtime/api/base"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
)

type ApplicationVersionSpec struct {
	base.ApplicationVersionSpec `json:",inline"`
	Workloads                   []generictypes.WorkloadDetails          `json:"workloads,omitempty"`
	TenantOperations            []generictypes.TenantOperationDetails   `json:"tenantOperations,omitempty"`
	ContentDeployments          []generictypes.ContentDeploymentDetails `json:"contentDeployments,omitempty"`
}

var _ generictypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (v *ApplicationVersionSpec) GetWorkloads() []generictypes.WorkloadDetails {
	return v.Workloads
}

func (v *ApplicationVersionSpec) GetTenantOperations() []generictypes.TenantOperationDetails {
	return v.TenantOperations
}

func (v *ApplicationVersionSpec) GetContentDeployments() []generictypes.ContentDeploymentDetails {
	return v.ContentDeployments
}

type ApplicationVersionStatus struct {
	base.ApplicationVersionStatus `json:",inline"`
}

var _ generictypes.ApplicationVersionStatus = &ApplicationVersionStatus{}
