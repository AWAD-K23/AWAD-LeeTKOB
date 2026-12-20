package api

import (
	"context"
	"sync"
)

// admissionBarrier tracks submission handlers in this API process. Publish
// waits for handlers that entered before it to commit or roll back.
type admissionBarrier struct {
	mu      sync.Mutex
	active  map[string]int
	drained map[string]chan struct{}
}

func (b *admissionBarrier) begin(lab string) func() {
	b.mu.Lock()
	if b.active == nil {
		b.active = make(map[string]int)
		b.drained = make(map[string]chan struct{})
	}
	if b.active[lab] == 0 {
		b.drained[lab] = make(chan struct{})
	}
	b.active[lab]++
	b.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			b.active[lab]--
			if b.active[lab] == 0 {
				delete(b.active, lab)
				close(b.drained[lab])
				delete(b.drained, lab)
			}
			b.mu.Unlock()
		})
	}
}

func (b *admissionBarrier) wait(ctx context.Context, lab string) error {
	for {
		b.mu.Lock()
		if b.active[lab] == 0 {
			b.mu.Unlock()
			return nil
		}
		drained := b.drained[lab]
		b.mu.Unlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-drained:
		}
	}
}
