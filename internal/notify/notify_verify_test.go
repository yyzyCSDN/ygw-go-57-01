package notify_test

import (
	"testing"

	"schemaregistry/internal/model"
	"schemaregistry/internal/registry"
)

func verTest(name string, number int, fields ...model.Field) model.Version {
	return model.Version{Name: name, Number: number, Fields: fields, State: model.Draft}
}

func fldTest(name string, required bool) model.Field {
	return model.Field{Name: name, Type: model.TypeString, Required: required}
}

func TestNotifyNoGapOnSnapshot(t *testing.T) {
	r := registry.New(nil)
	n := r.Notifier()
	if err := r.Register(verTest("event.schema", 1, fldTest("id", true))); err != nil {
		t.Fatalf("register v1: %v", err)
	}
	snapshot, seq, err := n.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if len(snapshot) != 1 {
		t.Fatalf("snapshot must include the registered event, got %d", len(snapshot))
	}
	if err := r.Register(verTest("event.schema", 2,
		fldTest("id", true), fldTest("name", false))); err != nil {
		t.Fatalf("register v2: %v", err)
	}
	events, err := n.ReplayAfter(seq)
	if err != nil {
		t.Fatalf("ReplayAfter: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("incremental events must not be lost after a snapshot")
	}
}
