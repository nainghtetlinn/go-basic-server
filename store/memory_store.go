package store

type MemoryStore struct {
	Data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		Data: make(map[string]string),
	}
}

func (ms *MemoryStore) Save(code string, url string) {
	ms.Data[code] = url
}

func (ms *MemoryStore) Get(code string) (string, bool) {
	url, exists := ms.Data[code]
	return url, exists
}
