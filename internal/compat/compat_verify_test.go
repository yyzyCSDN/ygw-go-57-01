package compat_test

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

func TestCompatUsesLatestBaseline(t *testing.T) {
	r := registry.New(nil)
	if err := r.Register(verTest("order", 1,
		fldTest("id", true), fldTest("note", false))); err != nil {
		t.Fatalf("register v1: %v", err)
	}
	if err := r.Register(verTest("order", 2,
		fldTest("id", true), fldTest("owner", true), fldTest("extra", false))); err != nil {
		t.Fatalf("register v2: %v", err)
	}
	err := r.Register(verTest("order", 3,
		fldTest("id", true), fldTest("extra", false)))
	if err == nil {
		t.Fatal("v3 must be rejected: it drops the required field owner of the latest baseline v2")
	}
}
