package facade

import (
	"github.com/sap/app-operator-runtime/pkg/types"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func isReady(obj ctrlclient.Object, status types.Status) bool {
	if status.GetObservedGeneration() != obj.GetGeneration() {
		return false
	}
	if cond := status.GetCondition(types.ConditionReady); cond == nil || cond.Status != metav1.ConditionTrue {
		return false
	}
	return true
}
