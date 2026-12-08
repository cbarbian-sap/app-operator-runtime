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

func (s *TenantOperationSpec) GetApplicationVersionName() string {
	return s.ApplicationVersionName
}

func (s *TenantOperationSpec) GetEvents() []string {
	return s.Events
}

type TenantOperationStatus struct {
	Status `json:",inline"`
}

var _ basetypes.TenantOperationStatus = &TenantOperationStatus{}
