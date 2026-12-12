package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
	smev1alpha2 "github.com/sap/cap-operator/pkg/apis/sme.sap.com/v1alpha2"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ctrlclient.Object
}

type ApplicationVersionSpec interface {
	coretypes.ApplicationVersionSpec
	GetResources() *ResourceTemplate
	GetWorkloads() []Workload
	GetTenantEvents() *TenantEventMapping
	GetContentEvents() *ContentEventMapping
}

type ApplicationVersionStatus interface {
	coretypes.ApplicationVersionStatus
}

// TODO: xxx: one of Deployment or Job must be specified
// +kubebuilder:object:generate=true
type Workload struct {
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name        string             `json:"name"`
	Type        string             `json:"type"`
	Labels      map[string]string  `json:"labels,omitempty"`
	Annotations map[string]string  `json:"annotations,omitempty"`
	Deployment  *DeploymentDetails `json:"deployment,omitempty"`
	Job         *JobDetails        `json:"job,omitempty"`
	Template    string             `json:"template,omitempty"`
}

const (
	WorkloadTypeService   = "Service"
	WorkloadTypeTenantJob = "TenantJob"
	WorkloadTypeConentJob = "ContentJob"
)

// +kubebuilder:object:generate=true
type 	TenantEventMapping struct {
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

// +kubebuilder:object:generate=true
type DeploymentDetails = smev1alpha2.DeploymentDetails

// +kubebuilder:object:generate=true
type JobDetails = smev1alpha2.JobDetails
