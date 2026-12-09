package types

import (
	"iter"

	correconciler "github.com/sap/component-operator-runtime/pkg/reconciler"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Status interface {
	GetObservedGeneration() int64
	SetObservedGeneration(observedGeneration int64)
	GetObservedDigest() string
	SetObservedDigest(observedDigest string)
	EachCondition() iter.Seq[*metav1.Condition]
	GetCondition(conditionType string) *metav1.Condition
	SetCondition(conditionType string, status metav1.ConditionStatus, reason string, message string)
	AddCondition(conditionType string, status metav1.ConditionStatus, reason string, message string) bool
	GetInventory() *[]*correconciler.InventoryItem
}
