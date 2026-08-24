package registry

import (
	"testing"

	"schemaregistry/internal/model"
)

func draft(name string, number int, fields ...model.Field) model.Version {
	return model.Version{Name: name, Number: number, Fields: fields, State: model.Draft}
}

func TestRegisterBasic(t *testing.T) {
	r := New(nil)
	version := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(version); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	latest, ok := r.LatestVersion("order")
	if !ok || latest.Number != 1 {
		t.Fatalf("latest version mismatch: %+v %v", latest, ok)
	}
	if !r.IsRegistered("order") {
		t.Fatal("order must be registered")
	}
}

func TestRegisterPromotesStagedDraft(t *testing.T) {
	r := New(nil)
	version := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Stage(version); err != nil {
		t.Fatalf("Stage failed: %v", err)
	}
	if r.IsRegistered("order") {
		t.Fatal("draft must not be visible as registered")
	}
	if err := r.Register(version); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if !r.IsRegistered("order") {
		t.Fatal("order must be registered after promotion")
	}
	versions := r.Versions("order")
	if len(versions) != 1 {
		t.Fatalf("expected one version, got %d", len(versions))
	}
}

func TestLatestVersionOrder(t *testing.T) {
	r := New(nil)
	first := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	second := draft("order", 2,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "owner", Type: model.TypeString, Required: true},
	)
	if err := r.Register(first); err != nil {
		t.Fatalf("Register v1 failed: %v", err)
	}
	if err := r.Register(second); err != nil {
		t.Fatalf("Register v2 failed: %v", err)
	}
	latest, _ := r.LatestVersion("order")
	if latest.Number != 2 {
		t.Fatalf("latest must be 2, got %d", latest.Number)
	}
	if latest.State != model.Registered {
		t.Fatalf("latest state must be registered, got %s", latest.State)
	}
}

func TestStageRejectsDuplicate(t *testing.T) {
	r := New(nil)
	version := draft("order", 1)
	if err := r.Stage(version); err != nil {
		t.Fatalf("Stage failed: %v", err)
	}
	if err := r.Stage(version); err == nil {
		t.Fatal("duplicate stage must be rejected")
	}
}
