package notify

import (
	"errors"
	"sort"
	"sync"

	"schemaregistry/internal/model"
)

// ErrNoSubscription 表示订阅号不存在。
var ErrNoSubscription = errors.New("subscription not found")

// Notifier 负责 schema 变更事件的分发：订阅方先取快照，再消费增量。
//
// 快照与增量共享同一份已提交历史 history，任何读取（Snapshot/Subscribe/Events/
// ReplayAfter）都会先把待提交区（pending 与 deferred）落盘进 history，再返回截止
// 序号——即 history 中最后一条事件的 Seq。这样快照包含的末条事件序号恰好等于
// 订阅游标，订阅方随后用 ReplayAfter(游标) 拉取增量时，序号严格大于游标的事件
// 全部补齐，既不重叠也不漏号。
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
// 事件先落入 pending 待提交区，批次攒满后随已提交历史落盘；读取路径也会兜底
// 落盘，因此即便批次未满，事件对后续快照与增量也立即可见。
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
// 与 Publish 共享同一份已提交历史：事件先落入 deferred 待提交区，批次攒满或任一
// 读取路径触发时落盘。原先 commitDeferred 在批次满时直接丢弃 deferred，导致注册
// 事件永久丢失、订阅方版本跳号；此处改为落盘进 history，保证事件不丢。
func (n *Notifier) QueuePending(e model.Event) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seq++
	e.Seq = n.seq
	n.deferred = append(n.deferred, e)
	n.commitDeferred()
	return nil
}

// commitDeferred 按批提交延迟事件；批次未满时保持挂起，由读取路径兜底落盘。
func (n *Notifier) commitDeferred() {
	if len(n.deferred) >= n.commitEvery {
		n.flushLocked()
	}
}

// Flush 把待发布事件合并进已提交历史。
func (n *Notifier) Flush() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.flushLocked()
}

// flushLocked 把 pending 与 deferred 中的待提交事件合并进已提交历史。
// 两条发布路径（Publish 与 QueuePending）各自递增序号，合并后按序号排序，
// 保证历史与增量均按发布顺序呈现，订阅方不会因先后交错而乱序。
// 调用方必须持有 n.mu。
func (n *Notifier) flushLocked() {
	if len(n.pending) == 0 && len(n.deferred) == 0 {
		return
	}
	n.history = append(n.history, n.pending...)
	n.history = append(n.history, n.deferred...)
	n.pending = nil
	n.deferred = nil
	sort.Slice(n.history, func(i, j int) bool { return n.history[i].Seq < n.history[j].Seq })
}

// lastSeqLocked 返回已提交历史中最后一条事件的序号；历史为空时返回 0。
// 该序号即快照截止序号，订阅方以此为游标拉取增量，保证快照与增量无缝衔接。
func (n *Notifier) lastSeqLocked() int64 {
	if len(n.history) == 0 {
		return 0
	}
	return n.history[len(n.history)-1].Seq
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
	return len(n.pending) + len(n.deferred)
}

// Seq 返回当前事件序号。
func (n *Notifier) Seq() int64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.seq
}
