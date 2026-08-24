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
	deferred    []model.Event
	commitBatch []model.Event
	commitEvery int
	subscribers map[int64]*Subscription
	nextID      int64
}

// NewNotifier 构造事件通知器。
func NewNotifier() *Notifier {
	return &Notifier{
		subscribers: make(map[int64]*Subscription),
		commitEvery: 3,
	}
}

// Publish 发布一条变更事件。
func (n *Notifier) Publish(e model.Event) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seq++
	e.Seq = n.seq
	n.pending = append(n.pending, e)
	n.commitBatch = append(n.commitBatch, e)
	if len(n.commitBatch) >= n.commitEvery {
		n.flushLocked()
		n.commitBatch = nil
	}
	return nil
}

// QueuePending 把事件放入延迟队列，等待后续统一提交。
func (n *Notifier) QueuePending(e model.Event) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seq++
	e.Seq = n.seq
	n.deferred = append(n.deferred, e)
	n.commitDeferred()
	return nil
}

// commitDeferred 按批提交延迟事件；批次未满时保持挂起。
func (n *Notifier) commitDeferred() {
	if len(n.deferred) >= n.commitEvery {
		n.deferred = n.deferred[:0]
	}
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
