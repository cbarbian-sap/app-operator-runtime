package facade

import (
	"github.com/sap/app-operator-runtime/internal/util"
	"github.com/sap/app-operator-runtime/pkg/types"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Facade[Spec any, Status any] struct {
	ctrlclient.Object
	Spec   Spec
	Status Status
}

func New[Spec any, Status any](obj ctrlclient.Object) Facade[Spec, Status] {
	return Facade[Spec, Status]{
		Object: obj,
		Spec:   util.GetSpec(obj).(Spec),
		Status: util.GetStatus(obj).(Status),
	}
}

func (f Facade[Spec, Status]) GetSpec() Spec {
	return f.Spec
}

func (f Facade[Spec, Status]) GetStatus() Status {
	return f.Status
}

type HavingStatusFacade[Spec any] struct {
	Facade[Spec, types.Status]
}

func HavingStatus[Spec any](obj ctrlclient.Object) HavingStatusFacade[Spec] {
	return HavingStatusFacade[Spec]{
		Facade: New[Spec, types.Status](obj),
	}
}

func (h HavingStatusFacade[Spec]) IsReady() bool {
	return isReady(h, h.Status)
}

type ApplicationFacade struct {
	Facade[types.ApplicationSpec, types.ApplicationStatus]
}

func Application(obj ctrlclient.Object) ApplicationFacade {
	return ApplicationFacade{
		Facade: New[types.ApplicationSpec, types.ApplicationStatus](obj),
	}
}

func (a ApplicationFacade) IsReady() bool {
	return isReady(a, a.Status)
}

type ApplicationVersionFacade struct {
	Facade[types.ApplicationVersionSpec, types.ApplicationVersionStatus]
}

func ApplicationVersion(obj ctrlclient.Object) ApplicationVersionFacade {
	return ApplicationVersionFacade{
		Facade: New[types.ApplicationVersionSpec, types.ApplicationVersionStatus](obj),
	}
}

func (v ApplicationVersionFacade) IsReady() bool {
	return isReady(v, v.Status)
}

type TenantFacade struct {
	Facade[types.TenantSpec, types.TenantStatus]
}

func Tenant(obj ctrlclient.Object) TenantFacade {
	return TenantFacade{
		Facade: New[types.TenantSpec, types.TenantStatus](obj),
	}
}

func (t TenantFacade) IsReady() bool {
	return isReady(t, t.Status)
}
