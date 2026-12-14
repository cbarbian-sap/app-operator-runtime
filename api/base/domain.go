package base

import (
	coretypes "github.com/sap/app-operator-runtime/api/core"
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ZZZDomain struct{}

func (d *ZZZDomain) ZZZBaseDomain() {}

type DomainSpec struct {
	Domain          string               `json:"domain"`
	Dns             basetypes.DnsConfig  `json:"dns,omitempty"`
	Tls             basetypes.TlsConfig  `json:"tls,omitempty"`
	IngressSelector metav1.LabelSelector `json:"ingressSelector,omitempty"`
}

var _ basetypes.DomainSpec = &DomainSpec{}

func (s *DomainSpec) ZZZBaseDomainSpec() {}

func (s *DomainSpec) GetDomain() string {
	return s.Domain
}

func (s *DomainSpec) GetDns() basetypes.DnsConfig {
	return s.Dns
}

func (s *DomainSpec) GetTls() basetypes.TlsConfig {
	return s.Tls
}

func (s *DomainSpec) GetIngressSelector() metav1.LabelSelector {
	return s.IngressSelector
}

type DomainStatus struct {
	coretypes.Status `json:",inline"`
}

var _ basetypes.DomainStatus = &DomainStatus{}

func (s *DomainStatus) ZZZBaseDomainStatus() {}
