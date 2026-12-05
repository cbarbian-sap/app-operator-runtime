package base

import "github.com/sap/app-operator-runtime/pkg/types"

type ApplicationVersionSpec struct {
	ApplicationName string       `json:"applicationName"`
	Version         types.SemVer `json:"version"`
}

var _ types.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (s *ApplicationVersionSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *ApplicationVersionSpec) GetVersion() types.SemVer {
	return s.Version
}

type ApplicationVersionStatus struct {
	Status                    `json:",inline"`
	CurrentApplicationVersion *types.Version `json:"currentApplicationVersion,omitempty"`
	NextApplicationVersion    *types.Version `json:"nextApplicationVersion,omitempty"`
}

var _ types.ApplicationVersionStatus = &ApplicationVersionStatus{}

func (s *ApplicationVersionStatus) GetCurrentApplicationVersion() *types.Version {
	return s.CurrentApplicationVersion
}

func (s *ApplicationVersionStatus) SetCurrentApplicationVersion(v *types.Version) {
	s.CurrentApplicationVersion = v
}

func (s *ApplicationVersionStatus) GetNextApplicationVersion() *types.Version {
	return s.NextApplicationVersion
}

func (s *ApplicationVersionStatus) SetNextApplicationVersion(v *types.Version) {
	s.NextApplicationVersion = v
}
