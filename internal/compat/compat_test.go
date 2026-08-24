package compat

import (
	"testing"

	"schemaregistry/internal/model"
)

func version(name string, number int, fields ...model.Field) model.Version {
	return model.Version{Name: name, Number: number, Fields: fields, State: model.Registered}
}

func field(name string, fieldType model.FieldType, required bool) model.Field {
	return model.Field{Name: name, Type: fieldType, Required: required}
}

func TestCheckPairBackwardRejectsRemovedRequired(t *testing.T) {
	base := version("order", 1, field("id", model.TypeString, true), field("owner", model.TypeString, true))
	candidate := version("order", 2, field("id", model.TypeString, true))
	result, err := CheckPair(base, candidate, model.Backward)
	if err != nil {
		t.Fatalf("CheckPair failed: %v", err)
	}
	if result.Compatible {
		t.Fatalf("removing a required field must break backward compatibility")
	}
}

func TestCheckPairBackwardAllowsOptionalRemoval(t *testing.T) {
	base := version("order", 1, field("id", model.TypeString, true), field("note", model.TypeString, false))
	candidate := version("order", 2, field("id", model.TypeString, true))
	result, err := CheckPair(base, candidate, model.Backward)
	if err != nil {
		t.Fatalf("CheckPair failed: %v", err)
	}
	if !result.Compatible {
		t.Fatalf("removing an optional field must stay compatible: %s", result.Reason)
	}
}

func TestCheckPairForwardRejectsRequiredAddition(t *testing.T) {
	base := version("order", 1, field("id", model.TypeString, true))
	candidate := version("order", 2, field("id", model.TypeString, true), field("owner", model.TypeString, true))
	result, err := CheckPair(base, candidate, model.Forward)
	if err != nil {
		t.Fatalf("CheckPair failed: %v", err)
	}
	if result.Compatible {
		t.Fatalf("adding a required field must break forward compatibility")
	}
}

func TestCheckPairFullBothDirections(t *testing.T) {
	base := version("order", 1, field("id", model.TypeString, true))
	candidate := version("order", 2, field("id", model.TypeString, true), field("note", model.TypeString, false))
	result, err := CheckPair(base, candidate, model.Full)
	if err != nil {
		t.Fatalf("CheckPair failed: %v", err)
	}
	if !result.Compatible {
		t.Fatalf("optional addition must be fully compatible: %s", result.Reason)
	}
}

func TestCheckPairRejectsDifferentSchemas(t *testing.T) {
	base := version("order", 1, field("id", model.TypeString, true))
	candidate := version("shipment", 1, field("id", model.TypeString, true))
	if _, err := CheckPair(base, candidate, model.Backward); err == nil {
		t.Fatal("different schema names must be rejected")
	}
}

func TestCheckPairRejectsSelfComparison(t *testing.T) {
	one := version("order", 1, field("id", model.TypeString, true))
	if _, err := CheckPair(one, one, model.Backward); err == nil {
		t.Fatal("self comparison must be rejected")
	}
}
