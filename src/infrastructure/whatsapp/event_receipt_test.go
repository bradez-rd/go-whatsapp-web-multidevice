package whatsapp

import (
	"context"
	"errors"
	"testing"
)

func TestWithReceiptWebhookSlotReleasesSlot(t *testing.T) {
	receiptWebhookSlots = make(chan struct{}, 1)
	t.Cleanup(func() {
		receiptWebhookSlots = make(chan struct{}, maxConcurrentReceiptWebhookDeliveries)
	})

	want := errors.New("delivery failed")
	if err := withReceiptWebhookSlot(context.Background(), func() error { return want }); !errors.Is(err, want) {
		t.Fatalf("expected delivery error, got %v", err)
	}
	if got := len(receiptWebhookSlots); got != 0 {
		t.Fatalf("expected released slot, got %d occupied", got)
	}
}

func TestWithReceiptWebhookSlotHonorsContextWhileSaturated(t *testing.T) {
	receiptWebhookSlots = make(chan struct{}, 1)
	receiptWebhookSlots <- struct{}{}
	t.Cleanup(func() {
		<-receiptWebhookSlots
		receiptWebhookSlots = make(chan struct{}, maxConcurrentReceiptWebhookDeliveries)
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := withReceiptWebhookSlot(ctx, func() error {
		called = true
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
	if called {
		t.Fatal("delivery must not start without a free slot")
	}
}
