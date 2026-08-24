package notify

import "schemaregistry/internal/model"

// ByKind 筛选指定类型的事件。
func ByKind(events []model.Event, kind model.EventKind) []model.Event {
	var out []model.Event
	for _, event := range events {
		if event.Kind == kind {
			out = append(out, event)
		}
	}
	return out
}
