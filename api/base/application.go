package base

import (
	core "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type ApplicationSpec struct {
	core.ApplicationSpec `json:",inline"`
	Resources            *basetypes.ResourceTemplate `json:"resources,omitempty"`
}

var _ basetypes.ApplicationSpec = &ApplicationSpec{}

func (a *ApplicationSpec) GetResources() *basetypes.ResourceTemplate {
	return a.Resources
}

type ApplicationStatus struct {
	core.ApplicationStatus `json:",inline"`
}

var _ basetypes.ApplicationStatus = &ApplicationStatus{}
