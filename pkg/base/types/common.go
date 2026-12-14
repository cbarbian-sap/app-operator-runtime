package types

// +kubebuilder:object:generate=true
type LocalObjectReference struct {
	// +optional
	APIVersion string `json:"apiVersion,omitempty"`
	// +kubebuilder:validation:MinLength=1
	Kind string `json:"kind"`
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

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
	DomainRefs []LocalObjectReference `json:"domainRefs,omitempty"`
	Routes     []Route                `json:"routes,omitempty"`
}

// +kubebuilder:object:generate=true
type Route struct {
	WorkloadName string `json:"workloadName"`
	Port         int32  `json:"port"`
	Path         string `json:"path,omitempty"`
}
