package model

import (
	"fmt"
	"strings"
)

// FieldType 表示 schema 字段允许的数据类型。
type FieldType string

const (
	TypeString FieldType = "string"
	TypeInt    FieldType = "int"
	TypeBool   FieldType = "bool"
	TypeArray  FieldType = "array"
	TypeObject FieldType = "object"
	TypeRef    FieldType = "ref"
)

// Field 描述 schema 版本中的一个字段。
type Field struct {
	Name     string
	Type     FieldType
	Required bool
	// Ref 仅在 Type 为 ref 时有效，形如 "orders" 或 "orders@2"。
	Ref string
}

// Validate 校验字段定义自身是否合法。
func (f Field) Validate() error {
	if strings.TrimSpace(f.Name) == "" {
		return fmt.Errorf("field name is empty")
	}
	switch f.Type {
	case TypeString, TypeInt, TypeBool, TypeArray, TypeObject:
		if strings.TrimSpace(f.Ref) != "" {
			return fmt.Errorf("field %s carries ref on non-ref type", f.Name)
		}
	case TypeRef:
		if !ValidRefSpec(f.Ref) {
			return fmt.Errorf("field %s has invalid ref spec %q", f.Name, f.Ref)
		}
	default:
		return fmt.Errorf("field %s has unknown type %q", f.Name, f.Type)
	}
	return nil
}

// RefName 返回 ref 字段引用的 schema 名称（不含版本）。
func (f Field) RefName() string {
	if f.Type != TypeRef {
		return ""
	}
	name, _, _, ok := ParseRefSpec(f.Ref)
	if !ok {
		return ""
	}
	return name
}

// RefVersion 返回 ref 字段引用的精确版本；未指定时返回 0。
func (f Field) RefVersion() int {
	if f.Type != TypeRef {
		return 0
	}
	_, version, exact, ok := ParseRefSpec(f.Ref)
	if !ok || !exact {
		return 0
	}
	return version
}

// ValidRefSpec 校验引用规格 "name" 或 "name@N"。
func ValidRefSpec(spec string) bool {
	_, _, _, ok := ParseRefSpec(spec)
	return ok
}

// ParseRefSpec 解析引用规格，返回名称、版本号、是否精确指定版本。
func ParseRefSpec(spec string) (name string, version int, exact bool, ok bool) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", 0, false, false
	}
	if at := strings.IndexByte(spec, '@'); at >= 0 {
		name = spec[:at]
		rest := spec[at+1:]
		if rest == "" {
			return "", 0, false, false
		}
		for _, r := range rest {
			if r < '0' || r > '9' {
				return "", 0, false, false
			}
		}
		version = 0
		for _, r := range rest {
			version = version*10 + int(r-'0')
		}
		if version <= 0 {
			return "", 0, false, false
		}
		return name, version, true, ValidSchemaName(name)
	}
	return spec, 0, false, ValidSchemaName(spec)
}
