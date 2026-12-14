package types

import (
	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"
)

type Domain interface {
	ZZZBtpDomain()
	basetypes.Domain
}

type DomainSpec interface {
	ZZZBtpDomainSpec()
	basetypes.DomainSpec
}

type DomainStatus interface {
	ZZZBtpDomainStatus()
	basetypes.DomainStatus
}

type DomainReconciler[A Application, V ApplicationVersion, T Tenant, D Domain] interface {
	basetypes.DomainReconciler[A, V, T, D]
}

type DomainGenerator[D Domain] interface {
	basetypes.DomainGenerator[D]
}
