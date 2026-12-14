package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ZZZDomain struct {
	base.ZZZDomain `json:",inline"`
}

func (d *ZZZDomain) ZZZBtpDomain() {}

type DomainSpec struct {
	base.DomainSpec `json:",inline"`
}

var _ btptypes.DomainSpec = &DomainSpec{}

func (s *DomainSpec) ZZZBtpDomainSpec() {}

type DomainStatus struct {
	base.DomainStatus `json:",inline"`
}

var _ btptypes.DomainStatus = &DomainStatus{}

func (s *DomainStatus) ZZZBtpDomainStatus() {}
