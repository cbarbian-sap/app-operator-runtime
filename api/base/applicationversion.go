package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationVersionSpec struct {
	core.ApplicationVersionSpec `json:",inline"`
	Resources                   *basetypes.ResourceTemplate    `json:"resources,omitempty"`
	Workloads                   []basetypes.Workload           `json:"workloads,omitempty"`
	TenantEvents                *basetypes.TenantEventMapping  `json:"tenantEvents,omitempty"`
	ContentEvents               *basetypes.ContentEventMapping `json:"contentEvents,omitempty"`
}

var _ basetypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (v *ApplicationVersionSpec) GetResources() *basetypes.ResourceTemplate {
	return v.Resources
}

func (v *ApplicationVersionSpec) GetWorkloads() []basetypes.Workload {
	return v.Workloads
}

func (v *ApplicationVersionSpec) GetTenantEvents() *basetypes.TenantEventMapping {
	return v.TenantEvents
}

func (v *ApplicationVersionSpec) GetContentEvents() *basetypes.ContentEventMapping {
	return v.ContentEvents
}

type ApplicationVersionStatus struct {
	core.ApplicationVersionStatus `json:",inline"`
}

var _ basetypes.ApplicationVersionStatus = &ApplicationVersionStatus{}
