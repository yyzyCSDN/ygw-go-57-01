package notify

import "schemaregistry/internal/model"

// Snapshot 返回当前已提交事件快照与快照截止序号。
// 截止序号取自已提交历史的最后一条事件，而非内部自增计数器，因此它严格等于
// 快照包含的末条事件序号。订阅方以此序号为游标调用 ReplayAfter 拉取增量，
// 序号大于游标的事件全部补齐，既不重叠也不漏号——避免快照与增量之间因新版本
// 注册而出现版本跳号。
func (n *Notifier) Snapshot() ([]model.Event, int64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	events := append([]model.Event(nil), n.history...)
	return events, n.lastSeqLocked(), nil
}

// ReplayAfter 返回序号大于 seq 的全部已提交事件。
// 先落盘待提交事件，保证快照建立后发布的新版本事件也能被订阅方补齐。
func (n *Notifier) ReplayAfter(seq int64) ([]model.Event, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	var out []model.Event
	for _, event := range n.history {
		if event.Seq > seq {
			out = append(out, event)
		}
	}
	return out, nil
}

// Subscribe 创建订阅：先取快照，之后通过 Next 消费增量。
// 快照与游标基于同一份已提交历史：游标即快照末条事件的序号，订阅方调用 Next
// 时据此拉取序号严格更大的增量事件，做到快照与增量无缝衔接、不漏事件。
func (n *Notifier) Subscribe() (*Subscription, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	n.nextID++
	sub := &Subscription{
		ID:       n.nextID,
		Snapshot: append([]model.Event(nil), n.history...),
		cursor:   n.lastSeqLocked(),
	}
	n.subscribers[sub.ID] = sub
	return sub, nil
}

// Next 返回该订阅自上次消费以来新产生的增量事件，并把游标推进到最新已提交序号。
// 先落盘待提交事件，保证快照建立后注册的新版本也会出现在增量里。
func (n *Notifier) Next(subID int64) ([]model.Event, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	sub, ok := n.subscribers[subID]
	if !ok {
		return nil, ErrNoSubscription
	}
	n.flushLocked()
	var out []model.Event
	for _, event := range n.history {
		if event.Seq > sub.cursor {
			out = append(out, event)
		}
	}
	if len(n.history) > 0 {
		sub.cursor = n.lastSeqLocked()
	}
	return out, nil
}

// Unsubscribe 注销订阅。
func (n *Notifier) Unsubscribe(id int64) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if _, ok := n.subscribers[id]; !ok {
		return ErrNoSubscription
	}
	delete(n.subscribers, id)
	return nil
}

// Subscription 表示一个订阅方的快照与增量游标。
type Subscription struct {
	ID       int64
	Snapshot []model.Event
	cursor   int64
}

// Cursor 返回订阅当前已消费到的事件序号。
func (s *Subscription) Cursor() int64 { return s.cursor }
