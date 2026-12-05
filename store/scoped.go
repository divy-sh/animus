package store

import "sync"

// ReadValue provides typed store access under a read lock.
func ReadValue[K comparable, V any, R any](key K, fn func(V, bool) R) R {
	lock := store.lockKey(key)
	lock.RLock()
	defer lock.RUnlock()

	value, ok := Get[K, V](key)
	return fn(value, ok)
}

// UpdateValue provides typed store access and mutation under one write lock.
func UpdateValue[K comparable, V any, R any](key K, fn func(V, bool) (V, bool, R)) R {
	lock := store.lockKey(key)
	lock.Lock()
	defer lock.Unlock()

	value, ok := Get[K, V](key)
	next, keep, result := fn(value, ok)
	if keep {
		Set(key, next)
	} else {
		Delete(key)
	}
	return result
}

// WithLocks executes fn while holding the provided keys' locks.
// It is primarily useful for multi-key operations.
func WithLocks[K comparable](keys []K, write bool, fn func()) {
	locks := make([]*sync.RWMutex, 0, len(keys))
	seen := make(map[K]struct{}, len(keys))
	for _, key := range keys {
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		lock := store.lockKey(key)
		if write {
			lock.Lock()
		} else {
			lock.RLock()
		}
		locks = append(locks, lock)
	}
	defer func() {
		for i := len(locks) - 1; i >= 0; i-- {
			if write {
				locks[i].Unlock()
			} else {
				locks[i].RUnlock()
			}
		}
	}()
	fn()
}
