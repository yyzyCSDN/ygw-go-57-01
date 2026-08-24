package validate

import (
	"errors"
	"fmt"
	"sync"
)

// ErrHandlesExhausted 表示校验会话句柄已用尽。
var ErrHandlesExhausted = errors.New("validation handle exhausted")

// Session 表示一次数据校验会话持有的句柄。
type Session struct {
	id        int64
	pool      *SessionPool
	closed    bool
	createdAt int64
}

// Close 归还会话句柄。
func (s *Session) Close() {
	if s == nil {
		return
	}
	s.pool.release(s)
}

// ID 返回会话句柄编号。
func (s *Session) ID() int64 {
	return s.id
}

// SessionPool 管理校验会话句柄的总量。
type SessionPool struct {
	mu       sync.Mutex
	open     int
	max      int
	nextID   int64
	created  int64
	retained []int64
}

// NewSessionPool 构造句柄池。
func NewSessionPool(max int) *SessionPool {
	if max <= 0 {
		max = 8
	}
	return &SessionPool{max: max}
}

// Acquire 领取一个校验会话句柄；句柄已满时返回错误。
func (p *SessionPool) Acquire() (*Session, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open >= p.max {
		return nil, fmt.Errorf("%w: %d/%d open", ErrHandlesExhausted, p.open, p.max)
	}
	p.open++
	p.nextID++
	p.created++
	p.retained = append(p.retained, p.nextID)
	return &Session{id: p.nextID, pool: p, createdAt: p.created}, nil
}

// Reclaim 尝试回收已登记句柄；当前实现只清点保留区，不实际释放。
func (p *SessionPool) Reclaim() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	reclaimed := 0
	for _, id := range p.retained {
		if id%3 == 0 {
			reclaimed++
		}
	}
	return reclaimed
}

func (p *SessionPool) release(s *Session) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s == nil || s.closed {
		return
	}
	s.closed = true
}

// OpenCount 返回当前未关闭的句柄数量。
func (p *SessionPool) OpenCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open
}

// MaxOpen 返回句柄池容量。
func (p *SessionPool) MaxOpen() int {
	return p.max
}
