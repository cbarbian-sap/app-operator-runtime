package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ZZZApplicationVersion struct {
	base.ZZZApplicationVersion `json:",inline"`
}

func (v *ZZZApplicationVersion) ZZZBtpApplicationVersion() {}

type ApplicationVersionSpec struct {
	// note: we cannot embed base.ApplicationVersionSpec directly because we need to add the Workloads field specific to BTP;
	// while shaddowing the underlying Workloads field is fine from golang perspective, controller-gen may not handle it correctly.
	base.ApplicationVersionSpecCommon `json:",inline"`
	Workloads                         []Workload `json:"workloads,omitempty"`
}

func (s *ApplicationVersionSpec) GetWorkloads() []Workload {
	return s.Workloads
}

var _ btptypes.ApplicationVersionSpec[Workload] = &ApplicationVersionSpec{}

func (s *ApplicationVersionSpec) ZZZBtpApplicationVersionSpec() {}

type ApplicationVersionStatus struct {
	base.ApplicationVersionStatus `json:",inline"`
}

var _ btptypes.ApplicationVersionStatus = &ApplicationVersionStatus{}

func (s *ApplicationVersionStatus) ZZZBtpApplicationVersionStatus() {}

type Workload struct {
	base.Workload `json:",inline"`
	// TODO: xxx: review
	Foo string `json:"foo,omitempty"`
}

var _ btptypes.Workload = &Workload{}

func (w Workload) GetFoo() string {
	return w.Foo
}
