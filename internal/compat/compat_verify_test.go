package compat_test

import (
	"testing"

	"schemaregistry/internal/compat"
	"schemaregistry/internal/model"
)

func verTest(number int, fields ...model.Field) model.Version {
	return model.Version{Name: "order", Number: number, Fields: fields, State: model.Registered}
}

func fldTest(name string, required bool) model.Field {
	return model.Field{Name: name, Type: model.TypeString, Required: required}
}

func TestCompatPairTraversalComplete(t *testing.T) {
	versions := []model.Version{
		verTest(1, fldTest("a", true)),
		verTest(2, fldTest("a", true), fldTest("b", true)),
		verTest(3, fldTest("a", true), fldTest("b", true), fldTest("c", true)),
		verTest(4, fldTest("a", true), fldTest("c", true)),
	}
	pairs, err := compat.CheckAllPairs(versions, model.Backward)
	if err != nil {
		t.Fatalf("CheckAllPairs: %v", err)
	}
	found := false
	for _, pair := range pairs {
		if pair.Candidate.Number == 4 && !pair.Result.Compatible {
			found = true
		}
	}
	if !found {
		t.Fatal("the last version pair was never checked")
	}
}
