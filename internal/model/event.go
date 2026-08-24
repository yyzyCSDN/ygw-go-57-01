package model

import "fmt"

// EventKind 表示注册中心发生的事件类型。
type EventKind int

const (
	EventRegistered EventKind = iota
	EventRolledBack
	EventSuperseded
	EventRefUpdated
)

// String 返回事件类型的展示文本。
func (k EventKind) String() string {
	switch k {
	case EventRegistered:
		return "registered"
	case EventRolledBack:
		return "rolled-back"
	case EventSuperseded:
		return "superseded"
	case EventRefUpdated:
		return "ref-updated"
	default:
		return "unknown"
	}
}

// Event 表示一次 schema 变更通知。
type Event struct {
	Kind    EventKind
	Schema  string
	Version int
	Seq     int64
	At      int64
}

// Describe 返回事件的展示文本。
func (e Event) Describe() string {
	return fmt.Sprintf("#%d %s %s@%d", e.Seq, e.Kind, e.Schema, e.Version)
}

// ValidationResult 表示一次数据校验的结果。
type ValidationResult struct {
	Valid   bool
	Errors  []string
	Schema  string
	Version int
}

// ErrorText 返回校验错误的合并文本。
func (r ValidationResult) ErrorText() string {
	if len(r.Errors) == 0 {
		return ""
	}
	out := r.Errors[0]
	for _, item := range r.Errors[1:] {
		out += "; " + item
	}
	return out
}
