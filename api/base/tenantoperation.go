package base

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantOperationSpec struct {
	TenantName             string `json:"tenantName"`
	ApplicationVersionName string `json:"applicationVersionName"`
	// +kubebuilder:validation:MinItems=1
	Events []string `json:"events"`
}

var _ basetypes.TenantOperationSpec = &TenantOperationSpec{}

func (s *TenantOperationSpec) GetTenantName() string {
	return s.TenantName
}

func (s *TenantOperationSpec) SetTenantName(name string) {
	s.TenantName = name
}

func (s *TenantOperationSpec) GetApplicationVersionName() string {
	return s.ApplicationVersionName
}

func (s *TenantOperationSpec) SetApplicationVersionName(name string) {
	s.ApplicationVersionName = name
}

func (s *TenantOperationSpec) GetEvents() []string {
	return s.Events
}

func (s *TenantOperationSpec) SetEvents(events []string) {
	s.Events = events
}

type TenantOperationStatus struct {
	Status `json:",inline"`
}

var _ basetypes.TenantOperationStatus = &TenantOperationStatus{}
