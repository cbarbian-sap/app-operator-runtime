package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
	smev1alpha2 "github.com/sap/cap-operator/pkg/apis/sme.sap.com/v1alpha2"
)

type ApplicationVersion interface {
	ZZZBaseApplicationVersion()
	coretypes.ApplicationVersion
}

// TODO: xxx: should W be a pointer type or not?

type ApplicationVersionSpec[W Workload] interface {
	ZZZBaseApplicationVersionSpec()
	coretypes.ApplicationVersionSpec
	GetResources() *ResourceTemplate
	GetWorkloads() []W
	GetTenantEvents() *TenantEventMapping
	GetContentEvents() *ContentEventMapping
	GetServiceExposures() []HostExposure
	GetTenantExposures() []DomainExposure
}

type ApplicationVersionStatus interface {
	ZZZBaseApplicationVersionStatus()
	coretypes.ApplicationVersionStatus
}

type Workload interface {
	GetType() string
	GetName() string
	GetTemplate() string
	GetDeployment() *Deployment
	GetJob() *Job
}

const (
	WorkloadTypeService   = "Service"
	WorkloadTypeTenantJob = "TenantJob"
	WorkloadTypeConentJob = "ContentJob"
)

// +kubebuilder:object:generate=true
type TenantEventMapping struct {
	Create  []TenantJobReference `json:"create,omitempty"`
	Upgrade []TenantJobReference `json:"upgrade,omitempty"`
	Update  []TenantJobReference `json:"update,omitempty"`
	Delete  []TenantJobReference `json:"delete,omitempty"`
}

// +kubebuilder:object:generate=true
type ContentEventMapping struct {
	Deploy   []ContentJobReference `json:"deploy,omitempty"`
	Undeploy []ContentJobReference `json:"undeploy,omitempty"`
}

// +kubebuilder:object:generate=true
type TenantJobReference struct {
	WorkloadName      string `json:"workloadName"`
	ContinueOnFailure bool   `json:"continueOnFailure,omitempty"`
}

// +kubebuilder:object:generate=true
type ContentJobReference struct {
	WorkloadName      string `json:"workloadName"`
	ContinueOnFailure bool   `json:"continueOnFailure,omitempty"`
}

// TODO: xxx: redefine

type Deployment = smev1alpha2.DeploymentDetails

type Job = smev1alpha2.JobDetails

type ApplicationVersionReconciler[A Application, V ApplicationVersion, T Tenant] interface {
	coretypes.ApplicationVersionReconciler[A, V, T]
}

type ApplicationVersionGenerator[A Application, V ApplicationVersion] interface {
	coretypes.ApplicationVersionGenerator[A, V]
}
