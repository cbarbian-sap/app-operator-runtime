package core

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type ZZZTenant struct{}

func (t *ZZZTenant) ZZZCoreTenant() {}

type TenantSpec struct {
	ApplicationName        string `json:"applicationName"`
	ApplicationVersionName string `json:"applicationVersionName,omitempty"`
}

var _ coretypes.TenantSpec = &TenantSpec{}

func (s *TenantSpec) ZZZCoreTenantSpec() {}

func (s *TenantSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *TenantSpec) GetApplicationVersionName() string {
	return s.ApplicationVersionName
}

type TenantStatus struct {
	Status                       `json:",inline"`
	CurrentApplicationVersion    *coretypes.Version `json:"currentApplicationVersion,omitempty"`
	ProcessingApplicationVersion *coretypes.Version `json:"processingApplicationVersion,omitempty"`
	NextApplicationVersion       *coretypes.Version `json:"nextApplicationVersion,omitempty"`
	Revision                     int64              `json:"revision,omitempty"`
	// +kubebuilder:validation:MinItems=1
	Events []string `json:"events,omitempty"`
}

var _ coretypes.TenantStatus = &TenantStatus{}

func (s *TenantStatus) ZZZCoreTenantStatus() {}

func (s *TenantStatus) GetCurrentApplicationVersion() *coretypes.Version {
	return s.CurrentApplicationVersion
}

func (s *TenantStatus) SetCurrentApplicationVersion(version *coretypes.Version) {
	s.CurrentApplicationVersion = version
}

func (s *TenantStatus) GetProcessingApplicationVersion() *coretypes.Version {
	return s.ProcessingApplicationVersion
}

func (s *TenantStatus) SetProcessingApplicationVersion(version *coretypes.Version) {
	s.ProcessingApplicationVersion = version
}

func (s *TenantStatus) GetNextApplicationVersion() *coretypes.Version {
	return s.NextApplicationVersion
}

func (s *TenantStatus) SetNextApplicationVersion(version *coretypes.Version) {
	s.NextApplicationVersion = version
}

func (s *TenantStatus) GetRevision() int64 {
	return s.Revision
}

func (s *TenantStatus) SetRevision(revision int64) {
	s.Revision = revision
}

func (s *TenantStatus) GetEvents() []string {
	return s.Events
}

func (s *TenantStatus) SetEvents(events []string) {
	s.Events = events
}
