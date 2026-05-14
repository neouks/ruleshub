package application

import (
	"context"
	"sync"
)

type Queue interface {
	Push(ctx context.Context, id string) error
	Pop(ctx context.Context) (string, error)
	Close()
}

type MemoryQueue struct {
	items chan string
	once  sync.Once
}

func NewMemoryQueue(size int) *MemoryQueue {
	if size <= 0 {
		size = 100
	}
	return &MemoryQueue{items: make(chan string, size)}
}

func (q *MemoryQueue) Push(ctx context.Context, id string) error {
	select {
	case q.items <- id:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *MemoryQueue) Pop(ctx context.Context) (string, error) {
	select {
	case id, ok := <-q.items:
		if !ok {
			return "", context.Canceled
		}
		return id, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (q *MemoryQueue) Close() {
	q.once.Do(func() {
		close(q.items)
	})
}
