package ref_test

import (
	"testing"

	"schemaregistry/internal/model"
	"schemaregistry/internal/registry"
)

func TestRefResolutionErrorNotSwallowed(t *testing.T) {
	r := registry.New(nil)
	version := model.Version{
		Name:   "order",
		Number: 1,
		State:  model.Draft,
		Fields: []model.Field{{Name: "customer", Type: model.TypeRef, Required: true, Ref: "customer"}},
	}
	if err := r.Register(version); err == nil {
		t.Fatal("registration must fail when a referenced schema is missing")
	}
}
