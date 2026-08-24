package model

import (
	"fmt"
	"strings"
)

// Schema 描述注册中心里的一个 schema 名称及其元信息。
type Schema struct {
	Name        string
	Description string
	CreatedAt   int64
}

// NewSchema 构造一个新 schema，校验名称合法性。
func NewSchema(name, description string, now int64) (Schema, error) {
	if !ValidSchemaName(name) {
		return Schema{}, fmt.Errorf("invalid schema name %q", name)
	}
	return Schema{Name: name, Description: description, CreatedAt: now}, nil
}

// ValidSchemaName 校验 schema 名称：1-64 个字符，仅允许小写字母、数字和点号。
func ValidSchemaName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, r := range name {
		lower := r >= 'a' && r <= 'z'
		digit := r >= '0' && r <= '9'
		if !lower && !digit && r != '.' {
			return false
		}
	}
	return true
}

// Describe 返回 schema 的展示文本。
func (s Schema) Describe() string {
	desc := strings.TrimSpace(s.Description)
	if desc == "" {
		return s.Name
	}
	return s.Name + " (" + desc + ")"
}
