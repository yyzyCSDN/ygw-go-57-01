package notify

import (
	"testing"

	"schemaregistry/internal/model"
)

func TestPublishThenFlushEvents(t *testing.T) {
	n := NewNotifier()
	if err := n.Publish(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 1}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}
	n.Flush()
	events := n.Events()
	if len(events) != 1 {
		t.Fatalf("expected one event, got %d", len(events))
	}
	if events[0].Seq != 1 || events[0].Schema != "order" {
		t.Fatalf("unexpected event: %+v", events[0])
	}
}

func TestPublishSequences(t *testing.T) {
	n := NewNotifier()
	_ = n.Publish(model.Event{Kind: model.EventRegistered, Schema: "a", Version: 1})
	_ = n.Publish(model.Event{Kind: model.EventRegistered, Schema: "b", Version: 1})
	n.Flush()
	if n.Seq() != 2 {
		t.Fatalf("expected seq 2, got %d", n.Seq())
	}
	if n.PendingCount() != 0 {
		t.Fatalf("pending must be empty after flush, got %d", n.PendingCount())
	}
}

func TestSubscribeUnsubscribe(t *testing.T) {
	n := NewNotifier()
	sub, err := n.Subscribe()
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	if len(sub.Snapshot) != 0 {
		t.Fatalf("expected empty snapshot, got %d", len(sub.Snapshot))
	}
	if err := n.Unsubscribe(sub.ID); err != nil {
		t.Fatalf("Unsubscribe failed: %v", err)
	}
	if err := n.Unsubscribe(sub.ID); err == nil {
		t.Fatal("double unsubscribe must fail")
	}
}

func TestByKindFilter(t *testing.T) {
	events := []model.Event{
		{Kind: model.EventRegistered, Schema: "a", Version: 1, Seq: 1},
		{Kind: model.EventSuperseded, Schema: "a", Version: 1, Seq: 2},
	}
	registered := ByKind(events, model.EventRegistered)
	if len(registered) != 1 || registered[0].Schema != "a" {
		t.Fatalf("unexpected filter result: %+v", registered)
	}
}
