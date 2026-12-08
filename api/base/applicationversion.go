package base

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationVersionSpec struct {
	ApplicationName string           `json:"applicationName"`
	Version         basetypes.SemVer `json:"version"`
}

var _ basetypes.ApplicationVersionSpec = &ApplicationVersionSpec{}

func (s *ApplicationVersionSpec) GetApplicationName() string {
	return s.ApplicationName
}

func (s *ApplicationVersionSpec) GetVersion() basetypes.SemVer {
	return s.Version
}

type ApplicationVersionStatus struct {
	Status `json:",inline"`
}

var _ basetypes.ApplicationVersionStatus = &ApplicationVersionStatus{}
