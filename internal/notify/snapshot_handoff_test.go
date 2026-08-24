package notify

import (
	"testing"

	"schemaregistry/internal/model"
)

// seqs 提取事件序号切片，便于断言连续不跳号。
func seqs(events []model.Event) []int64 {
	out := make([]int64, 0, len(events))
	for _, e := range events {
		out = append(out, e.Seq)
	}
	return out
}

// TestSnapshotReplayCoversRegistrationAfterSnapshot 复现"快照与增量衔接不上"：
// 订阅方取快照后，恰好有新版本注册（经 QueuePending 发布）。修复前快照截止
// 序号取自内部自增计数器、且待提交事件未落盘，导致：
//   - 快照不含该新版本事件；
//   - 截止序号已超前于已提交历史；
//   - ReplayAfter(截止序号) 也拿不到该事件（序号不大于截止序号）。
// 订阅方因此漏事件、版本跳号。修复后快照截止序号等于历史末条事件序号，
// ReplayAfter 能把快照之后注册的新版本补齐，全量事件序号连续不跳号。
func TestSnapshotReplayCoversRegistrationAfterSnapshot(t *testing.T) {
	n := NewNotifier()
	// 先发布一条已落盘事件，建立非空历史。
	if err := n.Publish(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 1}); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}
	n.Flush()

	snapshot, until, err := n.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot failed: %v", err)
	}
	if len(snapshot) != 1 || snapshot[0].Seq != 1 {
		t.Fatalf("snapshot must contain only seq 1, got %+v", seqs(snapshot))
	}
	if until != 1 {
		t.Fatalf("snapshot until-seq must equal last committed seq 1, got %d", until)
	}

	// 快照建立后，恰好有新版本注册（Register 走 QueuePending，批次未满时挂起）。
	if err := n.QueuePending(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 2}); err != nil {
		t.Fatalf("QueuePending failed: %v", err)
	}

	// 订阅方用快照截止序号拉增量，必须拿到刚注册的新版本事件，不能漏。
	delta, err := n.ReplayAfter(until)
	if err != nil {
		t.Fatalf("ReplayAfter failed: %v", err)
	}
	if len(delta) != 1 || delta[0].Seq != 2 || delta[0].Schema != "order" || delta[0].Version != 2 {
		t.Fatalf("delta must be seq 2 order@2, got %+v", delta)
	}
}

// TestSubscribeNextCoversRegistrationAfterSubscribe 验证订阅游标同样不跳号：
// Subscribe 后注册的新版本，Next 必须补齐，且 Snapshot+Next 的并集与全量历史一致。
func TestSubscribeNextCoversRegistrationAfterSubscribe(t *testing.T) {
	n := NewNotifier()
	_ = n.Publish(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 1})
	n.Flush()

	sub, err := n.Subscribe()
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	if len(sub.Snapshot) != 1 || sub.Cursor() != 1 {
		t.Fatalf("snapshot must be seq 1, cursor 1, got len=%d cursor=%d", len(sub.Snapshot), sub.Cursor())
	}

	// 订阅建立后注册两个新版本（一个走 QueuePending，一个走 Publish）。
	_ = n.QueuePending(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 2})
	_ = n.Publish(model.Event{Kind: model.EventSuperseded, Schema: "order", Version: 1})

	delta, err := n.Next(sub.ID)
	if err != nil {
		t.Fatalf("Next failed: %v", err)
	}
	if got := seqs(delta); len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("delta must be seq [2 3], got %v", got)
	}
	if sub.Cursor() != 3 {
		t.Fatalf("cursor must advance to 3, got %d", sub.Cursor())
	}

	// 再次 Next：无新事件，游标不变。
	again, err := n.Next(sub.ID)
	if err != nil {
		t.Fatalf("Next(2) failed: %v", err)
	}
	if len(again) != 0 {
		t.Fatalf("second Next must be empty, got %+v", seqs(again))
	}
	if sub.Cursor() != 3 {
		t.Fatalf("cursor must stay 3, got %d", sub.Cursor())
	}

	// 全量历史 = 快照 ∪ 增量，序号连续 1..3 不跳号。
	full, _, _ := n.Snapshot()
	if got := seqs(full); len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("full history must be seq [1 2 3], got %v", got)
	}
}

// TestQueuePendingDoesNotDropEvents 验证延迟队列不再静默丢弃事件：
// 连续 QueuePending 超过批次阈值后，事件仍应出现在已提交历史中。
func TestQueuePendingDoesNotDropEvents(t *testing.T) {
	n := NewNotifier()
	for i := 1; i <= 5; i++ {
		if err := n.QueuePending(model.Event{Kind: model.EventRegistered, Schema: "order", Version: i}); err != nil {
			t.Fatalf("QueuePending(%d) failed: %v", i, err)
		}
	}
	events := n.Events()
	if got := seqs(events); len(got) != 5 {
		t.Fatalf("all 5 deferred events must survive, got %v", got)
	}
}

// TestSnapshotUntilSeqReflectsCommittedOnly 验证快照截止序号严格反映已提交历史，
// 而非内部自增计数器：PendingCount 中有挂起事件时，截止序号仍等于历史末条事件。
func TestSnapshotUntilSeqReflectsCommittedOnly(t *testing.T) {
	n := NewNotifier()
	_, until, _ := n.Snapshot()
	if until != 0 {
		t.Fatalf("empty notifier until-seq must be 0, got %d", until)
	}

	_ = n.Publish(model.Event{Kind: model.EventRegistered, Schema: "order", Version: 1})
	n.Flush()
	_, until, _ = n.Snapshot()
	if until != 1 {
		t.Fatalf("after one flush, until-seq must be 1, got %d", until)
	}

	// 再发布但未 flush，挂起事件不应让截止序号超前于已提交历史。
	_ = n.Publish(model.Event{Kind: model.EventRolledBack, Schema: "order", Version: 1})
	_, until, _ = n.Snapshot()
	if until != 2 {
		t.Fatalf("Snapshot must flush pending so until-seq reaches 2, got %d", until)
	}
}
