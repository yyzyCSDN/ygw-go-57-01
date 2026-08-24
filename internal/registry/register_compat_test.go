package registry

import (
	"strings"
	"testing"

	"schemaregistry/internal/model"
)

// TestRegisterRejectsIncompatibleAgainstLatestVersion 复现并锁定修复：
// 注册新版本时兼容性检查必须以当前最新已注册版本为基准，而非停留在更早版本。
//
// 场景（与线上事故一致）：
//   - v1: id(必填)
//   - v2: id(必填) + owner(必填)   —— 相对 v1 向后兼容，注册成功
//   - v3: id(必填)                 —— 相对 v2 删掉必填 owner，向后不兼容；
//                                      但相对 v1 向后兼容
//
// 若基准被钉死在 v1，v3 会被错误放行；修复后基准取最新 v2，v3 必须被拒绝。
func TestRegisterRejectsIncompatibleAgainstLatestVersion(t *testing.T) {
	r := New(nil)

	v1 := draft("order", 1, model.Field{Name: "id", Type: model.TypeString, Required: true})
	if err := r.Register(v1); err != nil {
		t.Fatalf("Register v1 failed: %v", err)
	}

	v2 := draft("order", 2,
		model.Field{Name: "id", Type: model.TypeString, Required: true},
		model.Field{Name: "owner", Type: model.TypeString, Required: true},
	)
	if err := r.Register(v2); err != nil {
		t.Fatalf("Register v2 failed: %v", err)
	}

	// v3 相对 v2 删掉了必填字段 owner，必须被拒。
	v3 := draft("order", 3, model.Field{Name: "id", Type: model.TypeString, Required: true})
	err := r.Register(v3)
	if err == nil {
		t.Fatal("Register v3 must be rejected: removing required field owner breaks compatibility against latest version")
	}
	if !strings.Contains(err.Error(), "rejected") && !strings.Contains(err.Error(), "compatibility") {
		t.Fatalf("unexpected error: %v", err)
	}

	// 被拒绝后，最新已注册版本应仍为 v2，不应出现 v3。
	latest, ok := r.LatestVersion("order")
	if !ok || latest.Number != 2 {
		t.Fatalf("latest must remain 2 after rejected v3, got %+v %v", latest, ok)
	}
}
