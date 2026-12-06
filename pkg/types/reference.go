package types

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/sap/app-operator-runtime/internal/util"
	cortypes "github.com/sap/component-operator-runtime/pkg/types"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apitypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	tagNotFoundPolicy = "notFoundPolicy"
	tagFallbackKeys   = "fallbackKeys"

	notFoundPolicyIgnoreOnDeletion = "ignoreOnDeletion"

	retryAfter = 10 * time.Second
)

type Reference[Referrer ctrlclient.Object] interface {
	Load(ctx context.Context, clnt ctrlclient.Client, referrer Referrer, tag reflect.StructTag) error
	Digest() string
}

// +kubebuilder:object:generate=true
type SecretReference struct {
	// +required
	// +kubebuilder:validation:MinLength=1
	Name   string            `json:"name"`
	data   map[string][]byte `json:"-"`
	loaded bool              `json:"-"`
}

var _ Reference[client.Object] = &SecretReference{}

func (r *SecretReference) Load(ctx context.Context, clnt client.Client, referrer client.Object, tag reflect.StructTag) error {
	if r.loaded {
		panic("reference already loaded")
	}
	namespace := referrer.GetNamespace()
	secret := &corev1.Secret{}
	if err := clnt.Get(ctx, apitypes.NamespacedName{Namespace: namespace, Name: r.Name}, secret); err != nil {
		if apierrors.IsNotFound(err) {
			if !referrer.GetDeletionTimestamp().IsZero() || ignoreNotFound(tag) {
				return nil
			}
			return cortypes.NewRetriableError(fmt.Errorf("error loading secret %s/%s: %w", namespace, r.Name, err), new(retryAfter))
		} else {
			return fmt.Errorf("error loading secret %s/%s: %w", namespace, r.Name, err)
		}
	}
	r.data = secret.Data
	r.loaded = true
	return nil
}

func (r *SecretReference) Digest() string {
	if !r.loaded {
		// note: xxx: we can't panic here because this might be called in case of not-found situations
		return ""
	}
	return util.CalculateDigest(r.data)
}

// Return the previously loaded secret data.
func (r *SecretReference) Data() map[string][]byte {
	if !r.loaded {
		// note: this panic indicates a programmatic error on the consumer side
		panic("access to unloaded reference")
	}
	return r.data
}

// +kubebuilder:object:generate=true
type SecretKeyReference struct {
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// +optional
	// +kubebuilder:validation:MinLength=1
	Key    string `json:"key,omitempty"`
	value  []byte `json:"-"`
	loaded bool   `json:"-"`
}

var _ Reference[client.Object] = &SecretKeyReference{}

func (r *SecretKeyReference) Load(ctx context.Context, clnt client.Client, referrer client.Object, tag reflect.StructTag) error {
	if r.loaded {
		panic("reference already loaded")
	}
	namespace := referrer.GetNamespace()
	secret := &corev1.Secret{}
	if err := clnt.Get(ctx, apitypes.NamespacedName{Namespace: namespace, Name: r.Name}, secret); err != nil {
		if apierrors.IsNotFound(err) {
			if !referrer.GetDeletionTimestamp().IsZero() || ignoreNotFound(tag) {
				return nil
			}
			return cortypes.NewRetriableError(fmt.Errorf("error loading secret %s/%s: %w", namespace, r.Name, err), new(retryAfter))
		} else {
			return fmt.Errorf("error loading secret %s/%s: %w", namespace, r.Name, err)
		}
	}
	if r.Key != "" {
		if value, ok := secret.Data[r.Key]; ok {
			r.value = value
			r.loaded = true
			return nil
		} else {
			return cortypes.NewRetriableError(fmt.Errorf("key %s not found in secret %s/%s", r.Key, namespace, r.Name), new(retryAfter))
		}
	} else {
		for _, key := range fallbackKeys(tag) {
			if value, ok := secret.Data[key]; ok {
				r.value = value
				r.loaded = true
				return nil
			}
		}
		return cortypes.NewRetriableError(fmt.Errorf("no matching key found in secret %s/%s", namespace, r.Name), new(retryAfter))
	}
}

func (r *SecretKeyReference) Digest() string {
	if !r.loaded {
		// note: xxx: we can't panic here because this might be called in case of not-found situations
		return ""
	}
	return util.Sha256hex(r.value)
}

func (r *SecretKeyReference) Value() []byte {
	if !r.loaded {
		// note: this panic indicates a programmatic error on the consumer side
		panic("access to unloaded reference")
	}
	return r.value
}

func ignoreNotFound(tag reflect.StructTag) bool {
	return tag.Get(tagNotFoundPolicy) == notFoundPolicyIgnoreOnDeletion
}

func fallbackKeys(tag reflect.StructTag) []string {
	if s := tag.Get(tagFallbackKeys); s != "" {
		return strings.Split(s, ",")
	}
	return nil
}
