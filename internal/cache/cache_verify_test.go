package cache_test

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

func TestCompatCacheInvalidatedOnRegister(t *testing.T) {
	r := registry.New(nil)
	if err := r.Register(verTest("order", 1,
		fldTest("id", true), fldTest("note", false))); err != nil {
		t.Fatalf("register v1: %v", err)
	}
	if err := r.Stage(verTest("order", 3,
		fldTest("id", true), fldTest("extra", false))); err != nil {
		t.Fatalf("stage v3: %v", err)
	}
	first, err := r.CheckCompatibility("order", 3, model.Backward)
	if err != nil {
		t.Fatalf("first check: %v", err)
	}
	if !first.Compatible {
		t.Fatalf("v3 must be compatible with the v1 baseline: %s", first.Reason)
	}
	if err := r.Register(verTest("order", 2,
		fldTest("id", true), fldTest("owner", true), fldTest("extra", false))); err != nil {
		t.Fatalf("register v2: %v", err)
	}
	second, err := r.CheckCompatibility("order", 3, model.Backward)
	if err != nil {
		t.Fatalf("second check: %v", err)
	}
	if second.Compatible {
		t.Fatal("compat cache must be invalidated when a new version is registered")
	}
}
