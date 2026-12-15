package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

// +kubebuilder:object:generate=true
type ResourceTemplate struct {
	Template string `json:"template,omitempty"`
}

// +kubebuilder:object:generate=true
type HostExposure struct {
	Hostnames      []string `json:"hostnames,omitempty"`
	DomainExposure `json:",inline"`
}

// +kubebuilder:object:generate=true
type DomainExposure struct {
	DomainRefs []coretypes.LocalObjectReference `json:"domainRefs,omitempty" notFoundPolicy:"ignoreOnDeletion"`
	Routes     []Route                          `json:"routes,omitempty"`
}

// +kubebuilder:object:generate=true
type Route struct {
	WorkloadName string `json:"workloadName"`
	Port         int32  `json:"port"`
	Path         string `json:"path,omitempty"`
}
