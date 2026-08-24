package registry

import (
	"testing"

	"schemaregistry/internal/model"
)

func draft(name string, number int, fields ...model.Field) model.Version {
	return model.Version{Name: name, Number: number, Fields: fields, State: model.Draft}
}

func TestRegisterBasic(t *testing.T) {
	r := New(nil)
	version := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(version); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	latest, ok := r.LatestVersion("order")
	if !ok || latest.Number != 1 {
		t.Fatalf("latest version mismatch: %+v %v", latest, ok)
	}
	if !r.IsRegistered("order") {
		t.Fatal("order must be registered")
	}
}

func TestRegisterPromotesStagedDraft(t *testing.T) {
	r := New(nil)
	version := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Stage(version); err != nil {
		t.Fatalf("Stage failed: %v", err)
	}
	if r.IsRegistered("order") {
		t.Fatal("draft must not be visible as registered")
	}
	if err := r.Register(version); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if !r.IsRegistered("order") {
		t.Fatal("order must be registered after promotion")
	}
	versions := r.Versions("order")
	if len(versions) != 1 {
		t.Fatalf("expected one version, got %d", len(versions))
	}
}

func TestLatestVersionOrder(t *testing.T) {
	r := New(nil)
	first := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	second := draft("order", 2,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "owner", Type: model.TypeString, Required: true},
	)
	if err := r.Register(first); err != nil {
		t.Fatalf("Register v1 failed: %v", err)
	}
	if err := r.Register(second); err != nil {
		t.Fatalf("Register v2 failed: %v", err)
	}
	latest, _ := r.LatestVersion("order")
	if latest.Number != 2 {
		t.Fatalf("latest must be 2, got %d", latest.Number)
	}
	if latest.State != model.Registered {
		t.Fatalf("latest state must be registered, got %s", latest.State)
	}
}

func TestStageRejectsDuplicate(t *testing.T) {
	r := New(nil)
	version := draft("order", 1)
	if err := r.Stage(version); err != nil {
		t.Fatalf("Stage failed: %v", err)
	}
	if err := r.Stage(version); err == nil {
		t.Fatal("duplicate stage must be rejected")
	}
}

// TestCheckCompatibilityInvalidatedOnRegister 复现兼容性结论缓存随注册失效：
// 注册新版本后，对同一候选版本重新检查必须基于最新基准重新计算，
// 而不是返回注册前缓存的旧结论。
func TestCheckCompatibilityInvalidatedOnRegister(t *testing.T) {
	r := New(nil)

	// v1: 仅必填 id。
	v1 := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(v1); err != nil {
		t.Fatalf("Register v1 failed: %v", err)
	}

	// v3 候选：仅必填 id。相对 v1 向后兼容（v1 的 id 仍在）。
	v3 := draft("order", 3, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Stage(v3); err != nil {
		t.Fatalf("Stage v3 failed: %v", err)
	}
	result, err := r.CheckCompatibility("order", 3, model.Backward)
	if err != nil {
		t.Fatalf("CheckCompatibility before register failed: %v", err)
	}
	if !result.Compatible {
		t.Fatalf("v3 must be backward-compatible with v1: %s", result.Reason)
	}

	// 注册 v2：必填 id + 必填 owner，向后兼容 v1（v1 的 id 仍在）。
	v2 := draft("order", 2,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "owner", Type: model.TypeString, Required: true},
	)
	if err := r.Register(v2); err != nil {
		t.Fatalf("Register v2 failed: %v", err)
	}

	// 重新检查 v3：基准已是 v2，v2 的必填 owner 在 v3 中缺失，必须判为不兼容。
	result, err = r.CheckCompatibility("order", 3, model.Backward)
	if err != nil {
		t.Fatalf("CheckCompatibility after register failed: %v", err)
	}
	if result.Compatible {
		t.Fatalf("v3 must be backward-incompatible with v2 after registration; stale cached result returned")
	}
}
