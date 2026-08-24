package compat

import (
	"testing"

	"schemaregistry/internal/model"
)

// stubSource 是测试用的基准源，返回切片中的最后一个版本作为最新版本。
type stubSource struct {
	versions map[string][]model.Version
}

func (s *stubSource) LatestVersion(name string) (model.Version, bool) {
	versions := s.versions[name]
	if len(versions) == 0 {
		return model.Version{}, false
	}
	return versions[len(versions)-1], true
}

// TestCheckAgainstLatestUsesLatestBaseline 锁定契约：兼容性检查必须以源中
// 当前最新的已注册版本作为基准，每次检查都重新读取，不缓存也不冻结。
//
// 基准源在两次检查之间推进到 v2 后，再检查 v3 必须以 v2 为基准。
func TestCheckAgainstLatestUsesLatestBaseline(t *testing.T) {
	source := &stubSource{versions: map[string][]model.Version{
		"order": {
			version("order", 1, field("id", model.TypeString, true)),
		},
	}}
	checker := NewChecker(source)

	// 第一次检查时只有 v1，v2 相对 v1 向后兼容，基准应为 v1。
	v2 := version("order", 2, field("id", model.TypeString, true), field("owner", model.TypeString, false))
	if result, err := checker.CheckAgainstLatest("order", v2, model.Backward); err != nil {
		t.Fatalf("first check failed: %v", err)
	} else if result.BaseNumber != 1 {
		t.Fatalf("first baseline must be 1, got %d", result.BaseNumber)
	}

	// 基准源推进到 v2：v2 含必填字段 owner。
	source.versions["order"] = append(source.versions["order"],
		version("order", 2, field("id", model.TypeString, true), field("owner", model.TypeString, true)))

	// v3 删掉了 v2 的必填字段 owner，相对 v2 向后不兼容；检查必须以 v2 为基准并拒绝。
	v3 := version("order", 3, field("id", model.TypeString, true))
	result, err := checker.CheckAgainstLatest("order", v3, model.Backward)
	if err != nil {
		t.Fatalf("second check failed: %v", err)
	}
	if result.Compatible {
		t.Fatalf("v3 must be rejected against latest baseline v2: %+v", result)
	}
	if result.BaseNumber != 2 {
		t.Fatalf("baseline must advance to latest version 2, got %d", result.BaseNumber)
	}
}
