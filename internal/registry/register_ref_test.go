package registry

import (
	"errors"
	"strings"
	"testing"

	"schemaregistry/internal/model"
	"schemaregistry/internal/ref"
)

// TestRegisterRejectsUnresolvedRef 验证：注册一个引用了尚未注册 schema 的版本时，
// 引用解析失败必须真实上报、注册必须失败，且不能留下指向错误版本的引用。
func TestRegisterRejectsUnresolvedRef(t *testing.T) {
	r := New(nil)
	version := draft("order", 1,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		// 引用未注册的 customer@2，旧实现会吞掉错误并合成指向 customer@2 的回退引用。
		model.Field{Name: "cust", Type: model.TypeRef, Ref: "customer@2", Required: false},
	)
	if err := r.Register(version); err == nil {
		t.Fatal("Register must fail when a referenced schema is not registered")
	}
	if r.IsRegistered("order") {
		t.Fatal("order must not be registered after a failed reference resolution")
	}
	// 不应留下指向 customer@2 的引用索引。
	for _, target := range r.RefTargets("order") {
		if target.Name == "customer" {
			t.Fatalf("no reference target must be recorded for unresolved customer, got %+v", target)
		}
	}
}

// TestRegisterRejectsUnresolvedLatestRef 验证：未指定版本的引用同样在目标未注册时失败。
func TestRegisterRejectsUnresolvedLatestRef(t *testing.T) {
	r := New(nil)
	version := draft("order", 1,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "cust", Type: model.TypeRef, Ref: "customer", Required: false},
	)
	if err := r.Register(version); err == nil {
		t.Fatal("Register must fail when a referenced schema is not registered")
	}
}

// TestRegisterRejectsUnknownVersion 验证：引用已注册 schema 的不存在版本时报错。
func TestRegisterRejectsUnknownVersion(t *testing.T) {
	r := New(nil)
	customer := draft("customer", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	order := draft("order", 1,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "cust", Type: model.TypeRef, Ref: "customer@9", Required: false},
	)
	err := r.Register(order)
	if err == nil {
		t.Fatal("Register must fail when the referenced version does not exist")
	}
	if !errors.Is(err, ref.ErrUnknownVersion) {
		t.Fatalf("error must wrap ErrUnknownVersion, got %v", err)
	}
}

// TestRegisterResolvesRegisteredRef 验证：被引用 schema 已注册时，引用正确解析到对应版本，
// 注册成功，且引用不指向错误版本。
func TestRegisterResolvesRegisteredRef(t *testing.T) {
	r := New(nil)
	customer := draft("customer", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(customer); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	order := draft("order", 1,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "cust", Type: model.TypeRef, Ref: "customer", Required: false},
	)
	if err := r.Register(order); err != nil {
		t.Fatalf("Register with resolvable ref failed: %v", err)
	}
	targets := r.RefTargets("order")
	found := false
	for _, target := range targets {
		if target.Name == "customer" && target.Version == 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("order must reference customer@1, got %+v", targets)
	}
}

// TestRegisterReportsUnresolvedSchemaError 验证：失败信息真实包含未知 schema 名称，
// 而不是被静默吞掉。
func TestRegisterReportsUnresolvedSchemaError(t *testing.T) {
	r := New(nil)
	version := draft("order", 1,
		model.Field{Name: "cust", Type: model.TypeRef, Ref: "ghost@1", Required: false},
	)
	err := r.Register(version)
	if err == nil {
		t.Fatal("expected resolution error")
	}
	if !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("error should name the unresolved schema, got %v", err)
	}
	if !errors.Is(err, ref.ErrUnknownSchema) {
		t.Fatalf("error must wrap ErrUnknownSchema, got %v", err)
	}
}
