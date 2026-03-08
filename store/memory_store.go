package store

import "sync"

type MemoryStore struct {
	mu   sync.RWMutex
	Data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		Data: make(map[string]string),
	}
}

func (ms *MemoryStore) Save(code string, url string) {
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.Data[code] = url
}

func (ms *MemoryStore) Get(code string) (string, bool) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	url, exists := ms.Data[code]
	return url, exists
}
