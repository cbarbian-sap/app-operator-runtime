package util

import (
	"math/rand"
	"time"
)

func AddJitter(d time.Duration, minPercent int, maxPercent int) time.Duration {
	if minPercent > maxPercent {
		return d
	}
	min := int64(minPercent)
	max := int64(maxPercent)
	return d + time.Duration((rand.Int63n(max-min+1)+min)*int64(d)/100)
}
