package util

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// TODO: xxx: find a better home for this
func ObjectKey(gvk schema.GroupVersionKind, name string) string {
	return gvk.Group + ":" + gvk.Kind + ":" + name
}
