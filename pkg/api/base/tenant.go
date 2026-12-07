package base

import (
	"github.com/sap/app-operator-runtime/pkg/types"
)

type TenantSpec struct {
	ApplicationName        string `json:"applicationName"`
	ApplicationVersionName string `json:"applicationVersionName,omitempty"`
}

var _ types.TenantSpec = &TenantSpec{}

func (s *TenantSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *TenantSpec) GetApplicationVersionName() string {
	return s.ApplicationVersionName
}

type TenantStatus struct {
	Status                       `json:",inline"`
	CurrentApplicationVersion    *types.Version `json:"currentApplicationVersion,omitempty"`
	ProcessingApplicationVersion *types.Version `json:"processingApplicationVersion,omitempty"`
	NextApplicationVersion       *types.Version `json:"nextApplicationVersion,omitempty"`
	Revision                     int64          `json:"revision,omitempty"`
	Events                       []string       `json:"events,omitempty"`
}

var _ types.TenantStatus = &TenantStatus{}

func (s *TenantStatus) GetCurrentApplicationVersion() *types.Version {
	return s.CurrentApplicationVersion
}

func (s *TenantStatus) SetCurrentApplicationVersion(version *types.Version) {
	s.CurrentApplicationVersion = version
}

func (s *TenantStatus) GetProcessingApplicationVersion() *types.Version {
	return s.ProcessingApplicationVersion
}

func (s *TenantStatus) SetProcessingApplicationVersion(version *types.Version) {
	s.ProcessingApplicationVersion = version
}

func (s *TenantStatus) GetNextApplicationVersion() *types.Version {
	return s.NextApplicationVersion
}

func (s *TenantStatus) SetNextApplicationVersion(version *types.Version) {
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
