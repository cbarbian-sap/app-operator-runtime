package client

import (
	"context"
	"sync"
	"time"

	cortypes "github.com/sap/component-operator-runtime/pkg/types"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	apitypes "k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
)

func NewRetryingClient(clnt ctrlclient.Client, retryAfter time.Duration, nextRetryNotBefore time.Duration) ctrlclient.Client {
	return &clientImpl{
		Client:             clnt,
		inflightRetries:    make(map[apitypes.UID]time.Time),
		retryAfter:         retryAfter,
		nextRetryNotBefore: nextRetryNotBefore,
	}
}

type clientImpl struct {
	ctrlclient.Client
	mu                 sync.Mutex
	inflightRetries    map[apitypes.UID]time.Time
	retryAfter         time.Duration
	nextRetryNotBefore time.Duration
}

func (c *clientImpl) Apply(ctx context.Context, obj runtime.ApplyConfiguration, opts ...ctrlclient.ApplyOption) error {
	return c.Client.Apply(ctx, obj, opts...)
}

func (c *clientImpl) Create(ctx context.Context, obj ctrlclient.Object, opts ...ctrlclient.CreateOption) error {
	return c.retryIfEligible(c.Client.Create(ctx, obj, opts...), obj.GetUID())
}

func (c *clientImpl) Delete(ctx context.Context, obj ctrlclient.Object, opts ...ctrlclient.DeleteOption) error {
	return c.retryIfEligible(c.Client.Delete(ctx, obj, opts...), obj.GetUID())
}

func (c *clientImpl) Update(ctx context.Context, obj ctrlclient.Object, opts ...ctrlclient.UpdateOption) error {
	return c.retryIfEligible(c.Client.Update(ctx, obj, opts...), obj.GetUID())
}

func (c *clientImpl) Patch(ctx context.Context, obj ctrlclient.Object, patch ctrlclient.Patch, opts ...ctrlclient.PatchOption) error {
	return c.retryIfEligible(c.Client.Patch(ctx, obj, patch, opts...), obj.GetUID())
}

func (c *clientImpl) DeleteAllOf(ctx context.Context, obj ctrlclient.Object, opts ...ctrlclient.DeleteAllOfOption) error {
	return c.Client.DeleteAllOf(ctx, obj, opts...)
}

func (c *clientImpl) Status() ctrlclient.SubResourceWriter {
	return &subResourceClientImpl{SubResourceClient: c.Client.SubResource("status"), client: c}
}

func (c *clientImpl) SubResource(subResource string) ctrlclient.SubResourceClient {
	return &subResourceClientImpl{SubResourceClient: c.Client.SubResource(subResource), client: c}
}

func (c *clientImpl) retryIfEligible(err error, uid apitypes.UID) error {
	if apierrors.IsConflict(err) && uid != "" {
		c.mu.Lock()
		defer c.mu.Unlock()
		now := time.Now()
		for uid, notBefore := range c.inflightRetries {
			if notBefore.After(now) {
				delete(c.inflightRetries, uid)
			}
		}
		if _, ok := c.inflightRetries[uid]; !ok {
			c.inflightRetries[uid] = now.Add(c.nextRetryNotBefore)
			return cortypes.NewRetriableError(err, new(c.retryAfter))
		}
	}
	return err
}

type subResourceClientImpl struct {
	ctrlclient.SubResourceClient
	client *clientImpl
}

func (s *subResourceClientImpl) Create(ctx context.Context, obj ctrlclient.Object, subResource ctrlclient.Object, opts ...ctrlclient.SubResourceCreateOption) error {
	return s.client.retryIfEligible(s.SubResourceClient.Create(ctx, obj, subResource, opts...), obj.GetUID())
}

func (s *subResourceClientImpl) Update(ctx context.Context, obj ctrlclient.Object, opts ...ctrlclient.SubResourceUpdateOption) error {
	return s.client.retryIfEligible(s.SubResourceClient.Update(ctx, obj, opts...), obj.GetUID())
}

func (s *subResourceClientImpl) Patch(ctx context.Context, obj ctrlclient.Object, patch ctrlclient.Patch, opts ...ctrlclient.SubResourcePatchOption) error {
	return s.client.retryIfEligible(s.SubResourceClient.Patch(ctx, obj, patch, opts...), obj.GetUID())
}
