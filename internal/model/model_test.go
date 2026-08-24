package model

import "testing"

func TestNewSchemaValid(t *testing.T) {
	schema, err := NewSchema("order.edge", "订单数据", 100)
	if err != nil {
		t.Fatalf("NewSchema failed: %v", err)
	}
	if schema.Name != "order.edge" {
		t.Fatalf("unexpected name: %s", schema.Name)
	}
	if got := schema.Describe(); got != "order.edge (订单数据)" {
		t.Fatalf("unexpected describe: %s", got)
	}
}

func TestNewSchemaRejectsInvalidName(t *testing.T) {
	if _, err := NewSchema("Order", "", 1); err == nil {
		t.Fatal("uppercase name must be rejected")
	}
	if _, err := NewSchema("", "", 1); err == nil {
		t.Fatal("empty name must be rejected")
	}
}

func TestParseRefSpec(t *testing.T) {
	name, version, exact, ok := ParseRefSpec("customer")
	if !ok || name != "customer" || exact || version != 0 {
		t.Fatalf("unexpected parse: %s %d %v %v", name, version, exact, ok)
	}
	name, version, exact, ok = ParseRefSpec("customer@3")
	if !ok || name != "customer" || !exact || version != 3 {
		t.Fatalf("unexpected parse: %s %d %v %v", name, version, exact, ok)
	}
	if _, _, _, ok := ParseRefSpec("customer@"); ok {
		t.Fatal("empty version must be rejected")
	}
	if _, _, _, ok := ParseRefSpec("customer@0"); ok {
		t.Fatal("zero version must be rejected")
	}
}

func TestVersionValidateDuplicateFields(t *testing.T) {
	version := Version{
		Name:   "order",
		Number: 1,
		Fields: []Field{
			{Name: "id", Type: TypeString, Required: true},
			{Name: "id", Type: TypeInt, Required: false},
		},
		State: Draft,
	}
	if err := version.Validate(); err == nil {
		t.Fatal("duplicate fields must be rejected")
	}
}

func TestRefTargetKey(t *testing.T) {
	target := RefTarget{Name: "customer", Version: 2}
	if target.Key() != "customer@2" {
		t.Fatalf("unexpected key: %s", target.Key())
	}
}

func TestVersionNumbersSorted(t *testing.T) {
	versions := []Version{{Number: 3}, {Number: 1}, {Number: 2}}
	numbers := VersionNumbers(versions)
	if numbers[0] != 1 || numbers[1] != 2 || numbers[2] != 3 {
		t.Fatalf("unexpected order: %v", numbers)
	}
}
