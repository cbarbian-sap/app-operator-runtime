package core

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type ZZZTenantOperation struct{}

func (o *ZZZTenantOperation) ZZZCoreTenantOperation() {}

type TenantOperationSpec struct {
	TenantName             string `json:"tenantName"`
	ApplicationVersionName string `json:"applicationVersionName"`
	// +kubebuilder:validation:MinItems=1
	Events []string `json:"events"`
}

var _ coretypes.TenantOperationSpec = &TenantOperationSpec{}

func (s *TenantOperationSpec) ZZZCoreTenantOperationSpec() {}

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

var _ coretypes.TenantOperationStatus = &TenantOperationStatus{}

func (s *TenantOperationStatus) ZZZCoreTenantOperationStatus() {}
