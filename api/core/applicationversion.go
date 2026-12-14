package core

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"
)

type ZZZApplicationVersion struct{}

func (v *ZZZApplicationVersion) ZZZCoreApplicationVersion() {}

type ApplicationVersionSpec struct {
	ApplicationName string           `json:"applicationName"`
	Version         coretypes.SemVer `json:"version"`
}

var _ coretypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (s *ApplicationVersionSpec) ZZZCoreApplicationVersionSpec() {}

func (s *ApplicationVersionSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *ApplicationVersionSpec) GetVersion() coretypes.SemVer {
	return s.Version
}

type ApplicationVersionStatus struct {
	Status `json:",inline"`
}

var _ coretypes.ApplicationVersionStatus = &ApplicationVersionStatus{}

func (s *ApplicationVersionStatus) ZZZCoreApplicationVersionStatus() {}
