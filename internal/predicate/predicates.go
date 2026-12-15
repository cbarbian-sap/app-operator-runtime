package predicate

import (
	"fmt"
	"slices"

	"github.com/sap/app-operator-runtime/internal/facade"
	"github.com/sap/app-operator-runtime/internal/util"
	coretypes "github.com/sap/app-operator-runtime/pkg/core/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlevent "sigs.k8s.io/controller-runtime/pkg/event"
	ctrlpredicate "sigs.k8s.io/controller-runtime/pkg/predicate"
)

type ObservedGenerationZeroPredicate[T ctrlclient.Object] struct {
	ctrlpredicate.Funcs
}

func (ObservedGenerationZeroPredicate[T]) Update(e ctrlevent.UpdateEvent) bool {
	if util.IsNil(e.ObjectOld) {
		panic(fmt.Sprintf("update event has no old object to update: %v", e))
	}
	if util.IsNil(e.ObjectNew) {
		panic(fmt.Sprintf("update event has no new object to update: %v", e))
	}

	xobjectNew := facade.New[any, coretypes.Status](e.ObjectNew)

	return xobjectNew.Status.GetObservedGeneration() == 0
}

type ConditionChangedPredicate[T ctrlclient.Object] struct {
	ctrlpredicate.Funcs
}

func (ConditionChangedPredicate[T]) Update(e ctrlevent.UpdateEvent) bool {
	if util.IsNil(e.ObjectOld) {
		panic(fmt.Sprintf("update event has no old object to update: %v", e))
	}
	if util.IsNil(e.ObjectNew) {
		panic(fmt.Sprintf("update event has no new object to update: %v", e))
	}

	xobjectOld := facade.New[any, coretypes.Status](e.ObjectOld)
	xobjectNew := facade.New[any, coretypes.Status](e.ObjectNew)

	return !slices.EqualFunc(slices.Collect(xobjectOld.Status.EachCondition()), slices.Collect(xobjectNew.Status.EachCondition()), func(a, b *metav1.Condition) bool {
		return a.Type == b.Type && a.Status == b.Status && a.Reason == b.Reason && a.Message == b.Message
	})
}
