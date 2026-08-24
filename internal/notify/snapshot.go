package notify

import "schemaregistry/internal/model"

// Snapshot 返回当前已提交事件快照与快照截止序号。
func (n *Notifier) Snapshot() ([]model.Event, int64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	events := append([]model.Event(nil), n.history...)
	return events, n.seq, nil
}

// ReplayAfter 返回序号大于 seq 的全部已提交事件。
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
func (n *Notifier) Subscribe() (*Subscription, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	n.nextID++
	sub := &Subscription{
		ID:       n.nextID,
		Snapshot: append([]model.Event(nil), n.history...),
	}
	n.subscribers[sub.ID] = sub
	return sub, nil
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
}
