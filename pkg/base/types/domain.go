package types

import (
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Domain interface {
	ZZZBaseDomain()
	ctrlclient.Object
}

type DomainSpec interface {
	ZZZBaseDomainSpec()
	GetDomain() string
	GetTls() TlsConfig
	GetDns() DnsConfig
	GetIngressSelector() metav1.LabelSelector
}

type DomainStatus interface {
	ZZZBaseDomainStatus()
	coretypes.Status
}

// +kubebuilder:object:generate=true
type DnsConfig struct {
	Mode      string        `json:"mode"`
	Templates []DnsTemplate `json:"templates,omitempty"`
	Target    string        `json:"target,omitempty"`
}

// +kubebuilder:object:generate=true
type TlsConfig struct {
	Mode           string                `json:"mode"`
	ClientCaBundle string                `json:"clientCaBundle,omitempty"`
	CertManager    *CertManagerTlsConfig `json:"certManager,omitempty"`
	Gardener       *GardenerTlsConfig    `json:"gardener,omitempty"`
}

// +kubebuilder:object:generate=true
type DnsTemplate struct {
	Name   string `json:"name"`
	Target string `json:"target"`
}

// +kubebuilder:object:generate=true
type CertManagerTlsConfig struct {
	// TODO: xxx: use cert-manager.io type
	IssuerRef *coretypes.LocalObjectReference `json:"issuerRef,omitempty" notFoundPolicy:"ignoreOnDeletion"`
}

// +kubebuilder:object:generate=true
type GardenerTlsConfig struct {
}

type DomainReconciler[A Application, V ApplicationVersion, T Tenant, D Domain] interface {
	coretypes.Reconciler
}

type DomainGenerator[D Domain] interface {
	Generate(domain D) ([]ctrlclient.Object, error)
}
