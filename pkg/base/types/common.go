package types

// +kubebuilder:object:generate=true
type ResourceDetails struct {
	Template string `json:"template,omitempty"`
}
