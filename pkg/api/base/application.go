package base

import (
	"github.com/sap/app-operator-runtime/pkg/types"
)

type ApplicationSpec struct {
}

var _ types.ApplicationSpec = &ApplicationSpec{}

type ApplicationStatus struct {
	Status                    `json:",inline"`
	CurrentApplicationVersion *types.Version `json:"currentApplicationVersion,omitempty"`
	NextApplicationVersion    *types.Version `json:"nextApplicationVersion,omitempty"`
}

var _ types.ApplicationStatus = &ApplicationStatus{}

func (s *ApplicationStatus) GetCurrentApplicationVersion() *types.Version {
	return s.CurrentApplicationVersion
}

func (s *ApplicationStatus) SetCurrentApplicationVersion(version *types.Version) {
	s.CurrentApplicationVersion = version
}

func (s *ApplicationStatus) GetNextApplicationVersion() *types.Version {
	return s.NextApplicationVersion
}

func (s *ApplicationStatus) SetNextApplicationVersion(version *types.Version) {
	s.NextApplicationVersion = version
}
