package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ZZZApplication struct {
	core.ZZZApplication `json:",inline"`
}

func (a *ZZZApplication) ZZZBaseApplication() {}

type ApplicationSpec struct {
	core.ApplicationSpec `json:",inline"`
	Resources            *basetypes.ResourceTemplate `json:"resources,omitempty"`
}

var _ basetypes.ApplicationSpec = &ApplicationSpec{}

func (s *ApplicationSpec) ZZZBaseApplicationSpec() {}

func (s *ApplicationSpec) GetResources() *basetypes.ResourceTemplate {
	return s.Resources
}

type ApplicationStatus struct {
	core.ApplicationStatus `json:",inline"`
}

var _ basetypes.ApplicationStatus = &ApplicationStatus{}

func (s *ApplicationStatus) ZZZBaseApplicationStatus() {}
