package facade

import (
	"github.com/sap/app-operator-runtime/internal/util"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

type Facade[Spec any, Status coretypes.Status] struct {
	ctrlclient.Object
	Spec   Spec
	Status Status
}

// note: all of Object, Spec and Status are pointers; Object, because types implementing ctrlclient.Object are points,
// and Spec and Status are, because the util.GetSpec() and util.GetStatus() methods return pointers;
// therefore, Facade is not bigger than 16 (size of an interface variable) + (8..16) + (8..16) bytes (size of a pointer or interface variable),
// overall not bigger than 48 bytes
func New[Spec any, Status coretypes.Status](obj ctrlclient.Object) Facade[Spec, Status] {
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

func (f Facade[Spec, Status]) IsReady() bool {

	if f.Status.GetObservedGeneration() != f.GetGeneration() {
		return false
	}
	if cond := f.Status.GetCondition(coretypes.ConditionReady); cond == nil || cond.Status != metav1.ConditionTrue {
		return false
	}
	return true
}
