package mutation

import (
	"sync/atomic"
	"time"
)

var mutationState int64
var lastMutation time.Time

func init() {
	lastMutation = time.Now()
}

// Mutate triggers a mutation in the response generation
func Mutate() {
	atomic.AddInt64(&mutationState, 1)
	lastMutation = time.Now()
}

// GetMutationState returns current mutation state
func GetMutationState() int64 {
	return atomic.LoadInt64(&mutationState)
}

// ShouldMutate checks if it's time to mutate based on time
func ShouldMutate() bool {
	return time.Since(lastMutation) > 5*time.Minute
}

// GetDepth calculates response depth based on mutation state and attack count
func GetDepth(attackCount int) int {
	baseDepth := int(GetMutationState() % 10)
	return baseDepth + (attackCount % 5)
}
