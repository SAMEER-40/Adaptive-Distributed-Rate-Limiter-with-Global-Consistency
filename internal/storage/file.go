package storage

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// FileStorage is a simple persistent storage using a JSON file.
// It wraps InMemoryStorage and persists to disk on every write.
// WARNING: Not performant, only for local dev/testing without Redis.
type FileStorage struct {
	path string
	mem  *InMemoryStorage
	mu   sync.Mutex
}

// NewFileStorage creates a new FileStorage.
func NewFileStorage(path string) *FileStorage {
	fs := &FileStorage{
		path: path,
		mem:  NewInMemoryStorage(),
	}
	// Try to load existing data
	fs.load()
	return fs
}

func (fs *FileStorage) load() {
	file, err := os.Open(fs.path)
	if err != nil {
		return // File doesn't exist or can't be opened, start empty
	}
	defer file.Close()

	data := make(map[string]int64)
	if err := json.NewDecoder(file).Decode(&data); err == nil {
		fs.mem.mu.Lock()
		fs.mem.counters = data
		fs.mem.mu.Unlock()
	}
}

func (fs *FileStorage) save() {
	fs.mem.mu.RLock()
	data := fs.mem.counters
	fs.mem.mu.RUnlock()

	file, err := os.Create(fs.path)
	if err != nil {
		return
	}
	defer file.Close()

	json.NewEncoder(file).Encode(data)
}

func (fs *FileStorage) Increment(ctx context.Context, key string, delta int64) (int64, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.load() // Reload to get latest state from other process
	val, err := fs.mem.Increment(ctx, key, delta)
	fs.save()
	return val, err
}

func (fs *FileStorage) Set(ctx context.Context, key string, value int64) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.load()
	err := fs.mem.Set(ctx, key, value)
	fs.save()
	return err
}

func (fs *FileStorage) Get(ctx context.Context, key string) (int64, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	fs.load()
	return fs.mem.Get(ctx, key)
}

func (fs *FileStorage) PutLease(ctx context.Context, key string, ttl time.Duration, owner string) error {
	return fs.mem.PutLease(ctx, key, ttl, owner)
}

func (fs *FileStorage) Snapshot(ctx context.Context) (io.Reader, error) {
	return fs.mem.Snapshot(ctx)
}
