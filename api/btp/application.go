package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	"github.com/sap/app-operator-runtime/api/core"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ApplicationSpec struct {
	base.ApplicationSpec `json:",inline"`
}

var _ btptypes.ApplicationSpec = &ApplicationSpec{}

type ApplicationStatus struct {
	core.ApplicationStatus `json:",inline"`
}

var _ btptypes.ApplicationStatus = &ApplicationStatus{}
