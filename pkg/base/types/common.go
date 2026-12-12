package types

// +kubebuilder:object:generate=true
type ResourceTemplate struct {
	Template string `json:"template,omitempty"`
}
