package core

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type ZZZApplication struct{}

func (a *ZZZApplication) ZZZCoreApplication() {}

type ApplicationSpec struct {
}

var _ coretypes.ApplicationSpec = &ApplicationSpec{}

func (s *ApplicationSpec) ZZZCoreApplicationSpec() {}

type ApplicationStatus struct {
	Status                    `json:",inline"`
	CurrentApplicationVersion *coretypes.Version `json:"currentApplicationVersion,omitempty"`
	NextApplicationVersion    *coretypes.Version `json:"nextApplicationVersion,omitempty"`
}

var _ coretypes.ApplicationStatus = &ApplicationStatus{}

func (s *ApplicationStatus) ZZZCoreApplicationStatus() {}

func (s *ApplicationStatus) GetCurrentApplicationVersion() *coretypes.Version {
	return s.CurrentApplicationVersion
}

func (s *ApplicationStatus) SetCurrentApplicationVersion(version *coretypes.Version) {
	s.CurrentApplicationVersion = version
}

func (s *ApplicationStatus) GetNextApplicationVersion() *coretypes.Version {
	return s.NextApplicationVersion
}

func (s *ApplicationStatus) SetNextApplicationVersion(version *coretypes.Version) {
	s.NextApplicationVersion = version
}
