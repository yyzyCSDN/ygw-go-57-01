package cache_test

import (
	"strconv"
	"testing"

	"schemaregistry/internal/model"
	"schemaregistry/internal/registry"
)

func TestCacheEvictedReadNoNilPanic(t *testing.T) {
	r := registry.New(nil)
	version := model.Version{
		Name:   "plain",
		Number: 1,
		State:  model.Draft,
		Fields: []model.Field{{Name: "id", Type: model.TypeString, Required: true}},
	}
	if err := r.Register(version); err != nil {
		t.Fatalf("register: %v", err)
	}
	for i := 0; i < 100; i++ {
		result, err := r.Validate("plain", 1, map[string]any{"id": "o-" + strconv.Itoa(i)})
		if err != nil {
			t.Fatalf("validation %d failed: %v", i, err)
		}
		if !result.Valid {
			t.Fatalf("document %d must be valid: %v", i, result.Errors)
		}
	}
	result, err := r.Validate("plain", 1, map[string]any{"id": "o-0"})
	if err != nil {
		t.Fatalf("revalidation failed: %v", err)
	}
	if !result.Valid {
		t.Fatal("recomputed result must be valid")
	}
}
