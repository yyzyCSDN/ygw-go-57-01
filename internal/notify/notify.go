package notify

import (
	"errors"
	"sync"

	"schemaregistry/internal/model"
)

// ErrNoSubscription 表示订阅号不存在。
var ErrNoSubscription = errors.New("subscription not found")

// Notifier 负责 schema 变更事件的分发：订阅方先取快照，再消费增量。
type Notifier struct {
	mu          sync.Mutex
	seq         int64
	history     []model.Event
	pending     []model.Event
	subscribers map[int64]*Subscription
	nextID      int64
}

// NewNotifier 构造事件通知器。
func NewNotifier() *Notifier {
	return &Notifier{
		subscribers: make(map[int64]*Subscription),
	}
}

// Publish 发布一条变更事件。
func (n *Notifier) Publish(e model.Event) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seq++
	e.Seq = n.seq
	n.pending = append(n.pending, e)
	return nil
}

// Flush 把待发布事件合并进已提交历史。
func (n *Notifier) Flush() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
}

func (n *Notifier) flushLocked() {
	if len(n.pending) == 0 {
		return
	}
	n.history = append(n.history, n.pending...)
	n.pending = nil
}

// Events 返回全部已提交事件。
func (n *Notifier) Events() []model.Event {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
	return append([]model.Event(nil), n.history...)
}

// PendingCount 返回尚未提交的事件数量。
func (n *Notifier) PendingCount() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.pending)
}

// Seq 返回当前事件序号。
func (n *Notifier) Seq() int64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.seq
}
