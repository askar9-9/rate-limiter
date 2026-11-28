package memory

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"time"
)

var ErrKeyNotFound = errors.New("key not found")

type Entry struct {
	data      []byte
	createdAt time.Time
}

type Memory struct {
	rw sync.RWMutex
	m  map[string]Entry
}

func NewInMemory() *Memory {
	return &Memory{
		m: make(map[string]Entry),
	}
}
func (mr *Memory) Get(ctx context.Context, key string) ([]byte, error) {
	mr.rw.RLock()
	entry, ok := mr.m[key]
	mr.rw.RUnlock()
	if !ok {
		return nil, ErrKeyNotFound
	}

	return bytes.Clone(entry.data), nil
}
func (mr *Memory) Set(ctx context.Context, key string, value []byte) error {
	entry := Entry{
		data:      bytes.Clone(value),
		createdAt: time.Now(),
	}

	mr.rw.Lock()
	mr.m[key] = entry
	mr.rw.Unlock()

	return nil
}
func (mr *Memory) Delete(ctx context.Context, key string) error {
	mr.rw.Lock()
	delete(mr.m, key)
	mr.rw.Unlock()
	return nil
}
