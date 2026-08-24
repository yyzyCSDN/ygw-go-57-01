package model

import (
	"fmt"
	"sort"
)

// VersionState 表示 schema 版本的流转状态。
type VersionState int

const (
	Draft VersionState = iota
	Registered
	Superseded
	RolledBack
)

// String 返回版本状态的展示文本。
func (s VersionState) String() string {
	switch s {
	case Draft:
		return "draft"
	case Registered:
		return "registered"
	case Superseded:
		return "superseded"
	case RolledBack:
		return "rolled-back"
	default:
		return "unknown"
	}
}

// Version 是 schema 的一个版本，包含字段定义与状态。
type Version struct {
	Name      string
	Number    int
	Fields    []Field
	State     VersionState
	CreatedAt int64
}

// Validate 校验版本定义：名称、编号、字段与状态。
func (v Version) Validate() error {
	if !ValidSchemaName(v.Name) {
		return fmt.Errorf("invalid schema name %q", v.Name)
	}
	if v.Number <= 0 {
		return fmt.Errorf("version number must be positive")
	}
	if v.State < Draft || v.State > RolledBack {
		return fmt.Errorf("version %d has invalid state", v.Number)
	}
	seen := make(map[string]bool, len(v.Fields))
	for _, field := range v.Fields {
		if err := field.Validate(); err != nil {
			return err
		}
		if seen[field.Name] {
			return fmt.Errorf("duplicate field %q in version %d", field.Name, v.Number)
		}
		seen[field.Name] = true
	}
	return nil
}

// Field 返回指定名称的字段定义。
func (v Version) Field(name string) (Field, bool) {
	for _, field := range v.Fields {
		if field.Name == name {
			return field, true
		}
	}
	return Field{}, false
}

// RefFields 返回该版本声明的全部引用字段。
func (v Version) RefFields() []Field {
	var out []Field
	for _, field := range v.Fields {
		if field.Type == TypeRef {
			out = append(out, field)
		}
	}
	return out
}

// LatestVersion 从版本切片中挑选编号最大的一个。
func LatestVersion(versions []Version) (Version, bool) {
	if len(versions) == 0 {
		return Version{}, false
	}
	sorted := append([]Version(nil), versions...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Number < sorted[j].Number })
	return sorted[len(sorted)-1], true
}

// VersionNumbers 返回版本编号列表（升序）。
func VersionNumbers(versions []Version) []int {
	out := make([]int, 0, len(versions))
	for _, v := range versions {
		out = append(out, v.Number)
	}
	sort.Ints(out)
	return out
}
