package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
	smev1alpha2 "github.com/sap/cap-operator/pkg/apis/sme.sap.com/v1alpha2"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationVersion interface {
	ctrlclient.Object
}

type ApplicationVersionSpec interface {
	basetypes.ApplicationVersionSpec
	GetWorkloads() []WorkloadTemplate
}

type ApplicationVersionStatus interface {
	basetypes.ApplicationVersionStatus
}

// +kubebuilder:object:generate=true
// +kubebuilder:validation:ExactlyOneOf=deployment;job
type WorkloadTemplate struct {
	// Name of the workload; serves as suffix of the maintained dependents
	// +kubebuilder:validation:Pattern=^[a-z0-9]([-a-z0-9]*[a-z0-9])?$
	Name string `json:"name"`
	// Extra labels for the workload's dependents
	Labels map[string]string `json:"labels,omitempty"`
	// Extra annotations for the workload's dependents
	Annotations map[string]string `json:"annotations,omitempty"`
	// Definition of a deployment
	Deployment *DeploymentTemplate `json:"deployment,omitempty"`
	// Definition of a job
	Job *JobTemplate `json:"job,omitempty"`
}

// +kubebuilder:object:generate=true
type DeploymentTemplate = smev1alpha2.DeploymentDetails

// +kubebuilder:object:generate=true
type JobTemplate = smev1alpha2.JobDetails

// +kubebuilder:object:generate=true
type TenantOperationReference struct {
	WorkloadName      string   `json:"workloadName"`
	Events            []string `json:"events,omitempty"`
	ContinueOnFailure bool     `json:"continueOnFailure,omitempty"`
}

// +kubebuilder:object:generate=true
type ContentDeploymentReference struct {
	WorkloadName string `json:"workloadName"`
}
