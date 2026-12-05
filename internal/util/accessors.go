package util

import (
	"reflect"

	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func GetSpec(obj ctrlclient.Object) any {
	spec := reflect.ValueOf(obj).Elem().FieldByName("Spec")
	if spec.Kind() != reflect.Pointer {
		spec = spec.Addr()
	}
	return spec.Interface()
}

func GetStatus(obj ctrlclient.Object) any {
	status := reflect.ValueOf(obj).Elem().FieldByName("Status")
	if status.Kind() != reflect.Pointer {
		status = status.Addr()
	}
	return status.Interface()
}
