package util

import (
	"fmt"
	"reflect"

	apimeta "k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlapiutil "sigs.k8s.io/controller-runtime/pkg/client/apiutil"
)

func New[T ctrlclient.Object]() T {
	var x T
	v := reflect.ValueOf(&x).Elem()
	v.Set(reflect.New(v.Type().Elem()))
	return x
}

func NewList[T ctrlclient.Object](scheme *runtime.Scheme) (ctrlclient.ObjectList, error) {
	gvk, err := ctrlapiutil.GVKForObject(New[T](), scheme)
	if err != nil {
		return nil, fmt.Errorf("failed to get GVK for object: %w", err)
	}
	list, err := scheme.New(schema.GroupVersionKind{
		Group:   gvk.Group,
		Version: gvk.Version,
		Kind:    gvk.Kind + "List",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create new list object: %w", err)
	}
	// note: the following might panic in theory, but it never should
	return list.(ctrlclient.ObjectList), nil
}

func ExtractList[T ctrlclient.Object](list ctrlclient.ObjectList) ([]T, error) {
	items, err := apimeta.ExtractList(list)
	if err != nil {
		return nil, fmt.Errorf("failed to extract list: %w", err)
	}
	typedItems := make([]T, len(items))
	for i, item := range items {
		typedItem, ok := item.(T)
		if !ok {
			return nil, fmt.Errorf("failed to cast item to type %T", typedItem)
		}
		typedItems[i] = typedItem
	}
	return typedItems, nil
}
