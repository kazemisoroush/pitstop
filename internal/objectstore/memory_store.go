package objectstore

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"
)

// MemoryStore keeps objects in process memory so tests need no gateway.
type MemoryStore struct {
	mutex   sync.RWMutex
	objects map[string]memoryObject
	clock   func() time.Time
}

type memoryObject struct {
	body         []byte
	contentType  string
	lastModified time.Time
}

// NewMemoryStore builds an empty in-memory store stamped with the wall clock.
func NewMemoryStore() *MemoryStore {
	return NewMemoryStoreWithClock(time.Now)
}

// NewMemoryStoreWithClock builds an empty in-memory store that stamps objects from the given clock.
func NewMemoryStoreWithClock(clock func() time.Time) *MemoryStore {
	return &MemoryStore{objects: make(map[string]memoryObject), clock: clock}
}

// EnsureBucket is a no-op because memory needs no bucket.
func (store *MemoryStore) EnsureBucket(_ context.Context) error {
	return nil
}

// Put writes the body at the key, replacing anything already there.
func (store *MemoryStore) Put(_ context.Context, key string, body []byte, contentType string) error {
	if key == "" {
		return fmt.Errorf("put object: %w", ErrEmptyKey)
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	stored := make([]byte, len(body))
	copy(stored, body)

	store.objects[key] = memoryObject{body: stored, contentType: contentType, lastModified: store.clock()}

	return nil
}

// Get opens the object at the key.
func (store *MemoryStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	object, present := store.objects[key]
	if !present {
		return nil, fmt.Errorf("get object %q: %w", key, ErrObjectNotFound)
	}

	return io.NopCloser(bytes.NewReader(object.body)), nil
}

// List returns every object under the prefix, ordered by key.
func (store *MemoryStore) List(_ context.Context, prefix string) ([]ObjectInfo, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	infos := make([]ObjectInfo, 0)

	for key, object := range store.objects {
		if strings.HasPrefix(key, prefix) {
			infos = append(infos, ObjectInfo{
				Key:          key,
				SizeBytes:    int64(len(object.body)),
				LastModified: object.lastModified,
			})
		}
	}

	sort.Slice(infos, func(first int, second int) bool {
		return infos[first].Key < infos[second].Key
	})

	return infos, nil
}

// Delete removes every listed key, ignoring keys that are already gone.
func (store *MemoryStore) Delete(_ context.Context, keys []string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	for _, key := range keys {
		delete(store.objects, key)
	}

	return nil
}

// ObjectCount reports how many objects the store holds, for assertions in tests.
func (store *MemoryStore) ObjectCount() int {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	return len(store.objects)
}
