package validate

import (
	"testing"

	"schemaregistry/internal/cache"
	"schemaregistry/internal/model"
	"schemaregistry/internal/ref"
)

type testSource struct {
	versions map[string][]model.Version
}

func (s *testSource) Versions(name string) []model.Version {
	return s.versions[name]
}

func (s *testSource) IsRegistered(name string) bool {
	for _, v := range s.versions[name] {
		if v.State == model.Registered {
			return true
		}
	}
	return false
}

func TestValidateBasicValid(t *testing.T) {
	source := &testSource{versions: map[string][]model.Version{}}
	resolver := ref.NewResolver(source)
	validator := NewValidator(resolver, cache.NewValidateCache())
	version := model.Version{
		Name: "order", Number: 1, State: model.Registered,
		Fields: []model.Field{
			{Name: "id", Type: model.TypeString, Required: true},
			{Name: "count", Type: model.TypeInt, Required: false},
		},
	}
	result, err := validator.Validate(version, map[string]any{"id": "o-1", "count": 3})
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if !result.Valid {
		t.Fatalf("expected valid, got %v", result.Errors)
	}
}

func TestValidateMissingRequired(t *testing.T) {
	source := &testSource{versions: map[string][]model.Version{}}
	resolver := ref.NewResolver(source)
	validator := NewValidator(resolver, cache.NewValidateCache())
	version := model.Version{
		Name: "order", Number: 1, State: model.Registered,
		Fields: []model.Field{{Name: "id", Type: model.TypeString, Required: true}},
	}
	result, err := validator.Validate(version, map[string]any{})
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if result.Valid {
		t.Fatal("missing required field must fail validation")
	}
}

func TestValidateTypeMismatch(t *testing.T) {
	source := &testSource{versions: map[string][]model.Version{}}
	resolver := ref.NewResolver(source)
	validator := NewValidator(resolver, cache.NewValidateCache())
	version := model.Version{
		Name: "order", Number: 1, State: model.Registered,
		Fields: []model.Field{{Name: "count", Type: model.TypeInt, Required: true}},
	}
	result, err := validator.Validate(version, map[string]any{"count": "not-a-number"})
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if result.Valid {
		t.Fatal("type mismatch must fail validation")
	}
}

func TestValidateCachedResult(t *testing.T) {
	source := &testSource{versions: map[string][]model.Version{}}
	resolver := ref.NewResolver(source)
	c := cache.NewValidateCache()
	validator := NewValidator(resolver, c)
	version := model.Version{
		Name: "order", Number: 1, State: model.Registered,
		Fields: []model.Field{{Name: "id", Type: model.TypeString, Required: true}},
	}
	doc := map[string]any{"id": "o-1"}
	if _, err := validator.Validate(version, doc); err != nil {
		t.Fatalf("first Validate failed: %v", err)
	}
	if c.Size() != 1 {
		t.Fatalf("expected one cached result, got %d", c.Size())
	}
	result, err := validator.Validate(version, doc)
	if err != nil {
		t.Fatalf("second Validate failed: %v", err)
	}
	if !result.Valid {
		t.Fatalf("cached result must stay valid: %v", result.Errors)
	}
}
