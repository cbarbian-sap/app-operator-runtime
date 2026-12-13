package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
	smev1alpha2 "github.com/sap/cap-operator/pkg/apis/sme.sap.com/v1alpha2"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ctrlclient.Object
}

// TODO: xxx: should W be a pointer type or not?

type ApplicationVersionSpec[W Workload] interface {
	coretypes.ApplicationVersionSpec
	GetResources() *ResourceTemplate
	GetWorkloads() []W
	GetTenantEvents() *TenantEventMapping
	GetContentEvents() *ContentEventMapping
}

type ApplicationVersionStatus interface {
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

type Deployment = smev1alpha2.DeploymentDetails

type Job = smev1alpha2.JobDetails
