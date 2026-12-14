package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ZZZApplication struct {
	base.ZZZApplication `json:",inline"`
}

func (a *ZZZApplication) ZZZBtpApplication() {}

type ApplicationSpec struct {
	base.ApplicationSpec `json:",inline"`
}

var _ btptypes.ApplicationSpec = &ApplicationSpec{}

func (s *ApplicationSpec) ZZZBtpApplicationSpec() {}

type ApplicationStatus struct {
	base.ApplicationStatus `json:",inline"`
}

var _ btptypes.ApplicationStatus = &ApplicationStatus{}

func (s *ApplicationStatus) ZZZBtpApplicationStatus() {}
