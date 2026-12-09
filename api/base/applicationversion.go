package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationVersionSpec struct {
	core.ApplicationVersionSpec `json:",inline"`
	Resources                   *basetypes.ResourceDetails           `json:"resources,omitempty"`
	Workloads                   []basetypes.WorkloadDetails          `json:"workloads,omitempty"`
	TenantOperations            []basetypes.TenantOperationDetails   `json:"tenantOperations,omitempty"`
	ContentDeployments          []basetypes.ContentDeploymentDetails `json:"contentDeployments,omitempty"`
}

var _ basetypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (v *ApplicationVersionSpec) GetResources() *basetypes.ResourceDetails {
	return v.Resources
}

func (v *ApplicationVersionSpec) GetWorkloads() []basetypes.WorkloadDetails {
	return v.Workloads
}

func (v *ApplicationVersionSpec) GetTenantOperations() []basetypes.TenantOperationDetails {
	return v.TenantOperations
}

func (v *ApplicationVersionSpec) GetContentDeployments() []basetypes.ContentDeploymentDetails {
	return v.ContentDeployments
}

type ApplicationVersionStatus struct {
	core.ApplicationVersionStatus `json:",inline"`
}

var _ basetypes.ApplicationVersionStatus = &ApplicationVersionStatus{}
