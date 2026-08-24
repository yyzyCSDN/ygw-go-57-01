package cache

import (
	"testing"

	"schemaregistry/internal/model"
)

func TestCacheSetGet(t *testing.T) {
	c := NewCache(8)
	c.Set("k1", "v1")
	value, ok := c.Get("k1")
	if !ok || value != "v1" {
		t.Fatalf("unexpected get: %v %v", value, ok)
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatal("missing key must not be reported")
	}
}

func TestCacheEvictKeepsRecent(t *testing.T) {
	c := NewCache(4)
	for i := 0; i < 12; i++ {
		c.Set("k"+string(rune('0'+i)), i)
	}
	// 最近写入的条目必须仍然可读。
	recent := c.order[len(c.order)-1]
	if _, ok := c.Get(recent); !ok {
		t.Fatal("recent entry must be readable")
	}
}

func TestCompatCacheRoundTrip(t *testing.T) {
	c := NewCompatCache()
	key := c.Key("order", 3, model.Backward)
	result := model.CompatResult{
		Compatible:      true,
		BaseName:        "order",
		BaseNumber:      1,
		CandidateNumber: 3,
		Mode:            model.Backward,
	}
	c.Set(key, result)
	got, ok := c.Get(key)
	if !ok || !got.Compatible || got.BaseNumber != 1 {
		t.Fatalf("unexpected compat cache read: %+v %v", got, ok)
	}
}

func TestValidateCacheRoundTrip(t *testing.T) {
	c := NewValidateCache()
	key := c.Key("order", 1, 42)
	result := &model.ValidationResult{Valid: true, Schema: "order", Version: 1}
	c.Set(key, result)
	got, ok := c.Get(key)
	if !ok || got == nil || !got.Valid {
		t.Fatalf("unexpected validate cache read: %+v %v", got, ok)
	}
}
