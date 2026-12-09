package base

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type TenantSpec struct {
	ApplicationName        string `json:"applicationName"`
	ApplicationVersionName string `json:"applicationVersionName,omitempty"`
}

var _ basetypes.TenantSpec = &TenantSpec{}

func (s *TenantSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *TenantSpec) GetApplicationVersionName() string {
	return s.ApplicationVersionName
}

type TenantStatus struct {
	Status                       `json:",inline"`
	CurrentApplicationVersion    *basetypes.Version `json:"currentApplicationVersion,omitempty"`
	ProcessingApplicationVersion *basetypes.Version `json:"processingApplicationVersion,omitempty"`
	NextApplicationVersion       *basetypes.Version `json:"nextApplicationVersion,omitempty"`
	Revision                     int64              `json:"revision,omitempty"`
	// +kubebuilder:validation:MinItems=1
	Events []string `json:"events,omitempty"`
}

var _ basetypes.TenantStatus = &TenantStatus{}

func (s *TenantStatus) GetCurrentApplicationVersion() *basetypes.Version {
	return s.CurrentApplicationVersion
}

func (s *TenantStatus) SetCurrentApplicationVersion(version *basetypes.Version) {
	s.CurrentApplicationVersion = version
}

func (s *TenantStatus) GetProcessingApplicationVersion() *basetypes.Version {
	return s.ProcessingApplicationVersion
}

func (s *TenantStatus) SetProcessingApplicationVersion(version *basetypes.Version) {
	s.ProcessingApplicationVersion = version
}

func (s *TenantStatus) GetNextApplicationVersion() *basetypes.Version {
	return s.NextApplicationVersion
}

func (s *TenantStatus) SetNextApplicationVersion(version *basetypes.Version) {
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
