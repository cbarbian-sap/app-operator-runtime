package btp

import (
	base "github.com/sap/app-operator-runtime/api/base"
	"github.com/sap/app-operator-runtime/api/core"
	btptypes "github.com/sap/app-operator-runtime/pkg/btp/types"
)

type ApplicationVersionSpec struct {
	// note: we cannot embed base.ApplicationVersionSpec directly because we need to add the Workloads field specific to BTP;
	// while shaddowing the underlying Workloads field is fine from golang perspective, controller-gen may not handle it correctly.
	base.ApplicationVersionSpecCommon `json:",inline"`
	Workloads                         []Workload `json:"workloads,omitempty"`
}

func (v *ApplicationVersionSpec) GetWorkloads() []Workload {
	return v.Workloads
}

var _ btptypes.ApplicationVersionSpec[Workload] = &ApplicationVersionSpec{}

type ApplicationVersionStatus struct {
	core.ApplicationVersionStatus `json:",inline"`
}

var _ btptypes.ApplicationVersionStatus = &ApplicationVersionStatus{}

type Workload struct {
	base.Workload `json:",inline"`
	// TODO: xxx: review
	Foo string `json:"foo,omitempty"`
}

var _ btptypes.Workload = &Workload{}

func (w Workload) GetFoo() string {
	return w.Foo
}
