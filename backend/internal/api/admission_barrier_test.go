package api

import (
	"context"
	"testing"
	"time"
)

func TestAdmissionBarrierWaitsForAllHandlersAndAllowsReuse(t *testing.T) {
	var barrier admissionBarrier
	first := barrier.begin("lab")
	second := barrier.begin("lab")
	waitDone := make(chan error, 1)
	go func() {
		waitDone <- barrier.wait(context.Background(), "lab")
	}()

	first()
	first() // A duplicate cleanup must not decrement the other handler.
	select {
	case err := <-waitDone:
		t.Fatalf("barrier drained while another handler remained: %v", err)
	case <-time.After(20 * time.Millisecond):
	}

	second()
	select {
	case err := <-waitDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("barrier did not drain after all handlers released")
	}

	leave := barrier.begin("lab")
	leave()
	if err := barrier.wait(context.Background(), "lab"); err != nil {
		t.Fatalf("barrier was not reusable after draining: %v", err)
	}
}

func TestAdmissionBarrierWaitHonorsContext(t *testing.T) {
	var barrier admissionBarrier
	leave := barrier.begin("lab")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := barrier.wait(ctx, "lab"); err != context.Canceled {
		t.Fatalf("wait error %v, want context.Canceled", err)
	}
	leave()
}
