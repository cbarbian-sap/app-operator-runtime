package backoff

import (
	"sync"
	"time"

	"github.com/sap/app-operator-runtime/internal/util"
	"k8s.io/client-go/util/workqueue"
)

type Backoff struct {
	lock       sync.Mutex
	activities map[any]string
	limiter    workqueue.RateLimiter
}

func NewBackoff(limiter workqueue.RateLimiter) *Backoff {
	return &Backoff{
		activities: make(map[any]string),
		limiter:    limiter,
	}
}

func (b *Backoff) Next(item any, activity ...any) time.Duration {
	b.lock.Lock()
	defer b.lock.Unlock()

	activityDigest := util.CalculateDigest(activity...)

	if digest, ok := b.activities[item]; ok && digest != activityDigest {
		b.limiter.Forget([2]any{item, digest})
	}

	b.activities[item] = activityDigest
	return b.limiter.When([2]any{item, activityDigest})
}

func (b *Backoff) Forget(item any) {
	b.lock.Lock()
	defer b.lock.Unlock()

	if act, ok := b.activities[item]; ok {
		b.limiter.Forget([2]any{item, act})
	}

	delete(b.activities, item)
}
