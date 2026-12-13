package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

// note: we need this ApplicationVersionSpecCommon type because deriving layers cannot directly embed the full ApplicationVersionSpec
// and just shadow the Workloads attribute; whiile this works fine with respect to go itself, controller-gen will not handle it correctly;
// therefore, embedding layers should embed ApplicationVersionSpecCommon instead of the full ApplicationVersionSpec.
type ApplicationVersionSpecCommon struct {
	core.ApplicationVersionSpec `json:",inline"`
	Resources                   *basetypes.ResourceTemplate    `json:"resources,omitempty"`
	TenantEvents                *basetypes.TenantEventMapping  `json:"tenantEvents,omitempty"`
	ContentEvents               *basetypes.ContentEventMapping `json:"contentEvents,omitempty"`
}

func (v *ApplicationVersionSpecCommon) GetResources() *basetypes.ResourceTemplate {
	return v.Resources
}

func (v *ApplicationVersionSpecCommon) GetTenantEvents() *basetypes.TenantEventMapping {
	return v.TenantEvents
}

func (v *ApplicationVersionSpecCommon) GetContentEvents() *basetypes.ContentEventMapping {
	return v.ContentEvents
}

type ApplicationVersionSpec struct {
	ApplicationVersionSpecCommon `json:",inline"`
	Workloads                    []Workload `json:"workloads,omitempty"`
}

var _ basetypes.ApplicationVersionSpec[Workload] = &ApplicationVersionSpec{}

func (v *ApplicationVersionSpec) GetWorkloads() []Workload {
	return v.Workloads
}

type ApplicationVersionStatus struct {
	core.ApplicationVersionStatus `json:",inline"`
}

var _ basetypes.ApplicationVersionStatus = &ApplicationVersionStatus{}

type Workload struct {
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name        string                `json:"name"`
	Type        string                `json:"type"`
	Labels      map[string]string     `json:"labels,omitempty"`
	Annotations map[string]string     `json:"annotations,omitempty"`
	Template    string                `json:"template,omitempty"`
	Deployment  *basetypes.Deployment `json:"deployment,omitempty"`
	Job         *basetypes.Job        `json:"job,omitempty"`
}

var _ basetypes.Workload = &Workload{}

func (w Workload) GetType() string {
	return w.Type
}

func (w Workload) GetName() string {
	return w.Name
}

func (w Workload) GetTemplate() string {
	return w.Template
}

func (w Workload) GetDeployment() *basetypes.Deployment {
	return w.Deployment
}

func (w Workload) GetJob() *basetypes.Job {
	return w.Job
}
