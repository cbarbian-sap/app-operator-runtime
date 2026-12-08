package generic

import (
	"github.com/sap/app-operator-runtime/api/base"
	generictypes "github.com/sap/app-operator-runtime/pkg/generic/types"
)

type ApplicationSpec struct {
	base.ApplicationSpec `json:",inline"`
}

var _ generictypes.ApplicationSpec = &ApplicationSpec{}

type ApplicationStatus struct {
	base.ApplicationStatus `json:",inline"`
}

var _ generictypes.ApplicationStatus = &ApplicationStatus{}
