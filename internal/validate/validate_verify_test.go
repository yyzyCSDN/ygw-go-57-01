package validate_test

import (
	"testing"

	"schemaregistry/internal/model"
	"schemaregistry/internal/registry"
)

func verTest(name string, number int, fields ...model.Field) model.Version {
	return model.Version{Name: name, Number: number, Fields: fields, State: model.Draft}
}

func fldTest(name string, fieldType model.FieldType, required bool) model.Field {
	return model.Field{Name: name, Type: fieldType, Required: required}
}

func TestValidateRejectsUnregisteredRef(t *testing.T) {
	r := registry.New(nil)
	customer := verTest("customer", 1, fldTest("id", model.TypeString, true))
	if err := r.Register(customer); err != nil {
		t.Fatalf("register customer: %v", err)
	}
	order := verTest("order", 1, fldTest("customer", model.TypeRef, true))
	order.Fields[0].Ref = "customer"
	if err := r.Register(order); err != nil {
		t.Fatalf("register order: %v", err)
	}
	if err := r.Rollback("customer", 0); err != nil {
		t.Fatalf("rollback customer: %v", err)
	}
	result, err := r.Validate("order", 1, map[string]any{"customer": map[string]any{"id": "c-1"}})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if result.Valid {
		t.Fatal("validation must reject data referencing an unregistered schema")
	}
}
