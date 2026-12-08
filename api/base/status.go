package base

import (
	"iter"

	basetypes "github.com/sap/app-operator-runtime/pkg/base/types"

	correconciler "github.com/sap/component-operator-runtime/pkg/reconciler"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Status struct {
	ObservedGeneration int64                          `json:"observedGeneration"`
	ObservedDigest     string                         `json:"observedDigest,omitempty"`
	Conditions         []metav1.Condition             `json:"conditions,omitempty"`
	Inventory          []*correconciler.InventoryItem `json:"inventory,omitempty"`
}

var _ basetypes.Status = &Status{}

func (s *Status) GetObservedGeneration() int64 {
	return s.ObservedGeneration
}

func (s *Status) SetObservedGeneration(generation int64) {
	s.ObservedGeneration = generation
}

func (s *Status) GetObservedDigest() string {
	return s.ObservedDigest
}

func (s *Status) SetObservedDigest(observedDigest string) {
	s.ObservedDigest = observedDigest
}

func (s *Status) EachCondition() iter.Seq[*metav1.Condition] {
	return func(yield func(*metav1.Condition) bool) {
		for i := range s.Conditions {
			if !yield(&s.Conditions[i]) {
				return
			}
		}
	}
}

func (s *Status) GetCondition(conditionType string) *metav1.Condition {
	for i := range s.Conditions {
		if s.Conditions[i].Type == conditionType {
			return &s.Conditions[i]
		}
	}
	return nil
}

func (s *Status) SetCondition(conditionType string, status metav1.ConditionStatus, reason string, message string) {
	condition := s.GetCondition(conditionType)
	if condition == nil {
		s.Conditions = append(s.Conditions, metav1.Condition{
			Type: conditionType,
		})
		condition = &s.Conditions[len(s.Conditions)-1]
	}
	condition.Status = status
	condition.Reason = reason
	condition.Message = message
}

func (s *Status) AddCondition(conditionType string, status metav1.ConditionStatus, reason string, message string) bool {
	condition := s.GetCondition(conditionType)
	if condition != nil {
		return false
	}
	condition = &metav1.Condition{
		Type:    conditionType,
		Status:  status,
		Reason:  reason,
		Message: message,
	}
	s.Conditions = append(s.Conditions, *condition)
	return true
}

func (s *Status) GetInventory() *[]*correconciler.InventoryItem {
	return &s.Inventory
}
