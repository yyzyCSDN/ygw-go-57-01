package model

import (
	"fmt"
	"strconv"
)

// RefState 表示引用节点的流转状态。
type RefState int

const (
	Active RefState = iota
	Updating
	Removed
)

// String 返回引用节点状态的展示文本。
func (s RefState) String() string {
	switch s {
	case Active:
		return "active"
	case Updating:
		return "updating"
	case Removed:
		return "removed"
	default:
		return "unknown"
	}
}

// RefTarget 表示一条已解析的引用：schema 名称 + 具体版本号。
type RefTarget struct {
	Name    string
	Version int
}

// Key 返回引用目标的稳定字符串键。
func (t RefTarget) Key() string {
	return t.Name + "@" + strconv.Itoa(t.Version)
}

// Describe 返回引用目标的展示文本。
func (t RefTarget) Describe() string {
	return fmt.Sprintf("%s@%d", t.Name, t.Version)
}
