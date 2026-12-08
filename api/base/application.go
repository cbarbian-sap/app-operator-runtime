package base

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationSpec struct {
}

var _ basetypes.ApplicationSpec = &ApplicationSpec{}

type ApplicationStatus struct {
	Status                    `json:",inline"`
	CurrentApplicationVersion *basetypes.Version `json:"currentApplicationVersion,omitempty"`
	NextApplicationVersion    *basetypes.Version `json:"nextApplicationVersion,omitempty"`
}

var _ basetypes.ApplicationStatus = &ApplicationStatus{}

func (s *ApplicationStatus) GetCurrentApplicationVersion() *basetypes.Version {
	return s.CurrentApplicationVersion
}

func (s *ApplicationStatus) SetCurrentApplicationVersion(version *basetypes.Version) {
	s.CurrentApplicationVersion = version
}

func (s *ApplicationStatus) GetNextApplicationVersion() *basetypes.Version {
	return s.NextApplicationVersion
}

func (s *ApplicationStatus) SetNextApplicationVersion(version *basetypes.Version) {
	s.NextApplicationVersion = version
}
