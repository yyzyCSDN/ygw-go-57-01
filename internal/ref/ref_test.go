package ref

import (
	"testing"

	"schemaregistry/internal/model"
)

type staticSource struct {
	versions map[string][]model.Version
}

func (s *staticSource) Versions(name string) []model.Version {
	return s.versions[name]
}

func (s *staticSource) IsRegistered(name string) bool {
	for _, v := range s.versions[name] {
		if v.State == model.Registered {
			return true
		}
	}
	return false
}

func TestResolveExisting(t *testing.T) {
	source := &staticSource{versions: map[string][]model.Version{
		"customer": {
			{Name: "customer", Number: 1, State: model.Registered},
			{Name: "customer", Number: 2, State: model.Registered},
		},
	}}
	resolver := NewResolver(source)
	version := model.Version{
		Name:   "order",
		Number: 1,
		State:  model.Draft,
		Fields: []model.Field{{Name: "customer", Type: model.TypeRef, Required: true, Ref: "customer"}},
	}
	targets, err := resolver.Resolve("order", version)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(targets) != 1 || targets[0].Name != "customer" || targets[0].Version != 2 {
		t.Fatalf("unexpected targets: %+v", targets)
	}
}

func TestResolveExactVersion(t *testing.T) {
	source := &staticSource{versions: map[string][]model.Version{
		"customer": {
			{Name: "customer", Number: 1, State: model.Registered},
			{Name: "customer", Number: 2, State: model.Registered},
		},
	}}
	resolver := NewResolver(source)
	target, err := resolver.ResolveTarget("customer", 1)
	if err != nil {
		t.Fatalf("ResolveTarget failed: %v", err)
	}
	if target.Version != 1 {
		t.Fatalf("unexpected version: %d", target.Version)
	}
}

func TestFindTarget(t *testing.T) {
	targets := []model.RefTarget{{Name: "customer", Version: 2}}
	target, ok := FindTarget(targets, "customer")
	if !ok || target.Version != 2 {
		t.Fatalf("unexpected find result: %+v %v", target, ok)
	}
	if _, ok := FindTarget(targets, "missing"); ok {
		t.Fatal("missing target must not be found")
	}
}

func TestRefsOfUnknown(t *testing.T) {
	source := &staticSource{versions: map[string][]model.Version{}}
	resolver := NewResolver(source)
	if _, err := resolver.RefsOf("ghost"); err == nil {
		t.Fatal("unknown schema must produce an error")
	}
}
