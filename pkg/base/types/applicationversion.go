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
	GetResources() *ResourceDetails
	GetWorkloads() []WorkloadDetails
	GetTenantOperations() []TenantOperationDetails
	GetContentDeployments() []ContentDeploymentDetails
}

type ApplicationVersionStatus interface {
	coretypes.ApplicationVersionStatus
}

// +kubebuilder:object:generate=true
type WorkloadDetails struct {
	// Name of the workload; serves as suffix of the maintained dependents
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name string `json:"name"`
	// Extra labels for the workload's dependents
	Labels map[string]string `json:"labels,omitempty"`
	// Extra annotations for the workload's dependents
	Annotations map[string]string `json:"annotations,omitempty"`
	// Definition of a deployment
	Deployment *DeploymentDetails `json:"deployment,omitempty"`
	// Template for additional dependents
	Template string `json:"template,omitempty"`
}

// +kubebuilder:object:generate=true
type TenantOperationDetails struct {
	// Name of the operation; serves as suffix of the maintained dependents
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name string `json:"name"`
	// Extra labels for the operations's dependents
	Labels map[string]string `json:"labels,omitempty"`
	// Extra annotations for the operation's dependents
	Annotations map[string]string `json:"annotations,omitempty"`
	// Events that trigger this operation
	Events []string `json:"events,omitempty"`
	// Whether to continue executing subsequent operations if this one fails
	ContinueOnFailure bool `json:"continueOnFailure,omitempty"`
	// Definition of a job
	Job *JobDetails `json:"job,omitempty"`
	// Template for additional dependents
	Template string `json:"template,omitempty"`
}

// +kubebuilder:object:generate=true
type ContentDeploymentDetails struct {
	// Name of the content deployment; serves as suffix of the maintained dependents
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name string `json:"name"`
	// Extra labels for the content deployment's dependents
	Labels map[string]string `json:"labels,omitempty"`
	// Extra annotations for the content deployment's dependents
	Annotations map[string]string `json:"annotations,omitempty"`
	// Definition of a job
	Job *JobDetails `json:"job,omitempty"`
	// Template for additional dependents
	Template string `json:"template,omitempty"`
}

// +kubebuilder:object:generate=true
type DeploymentDetails = smev1alpha2.DeploymentDetails

// +kubebuilder:object:generate=true
type JobDetails = smev1alpha2.JobDetails
