package internal

import "sync"

type TypedSyncMap[K comparable, V any] struct {
	sync.Map
}

func (t *TypedSyncMap[K, V]) Load(key K) (value V, ok bool) {
	v, ok := t.Map.Load(key)
	if ok {
		return v.(V), ok
	}

	var nilV V
	return nilV, ok
}

func (t *TypedSyncMap[K, V]) Store(key K, value V) {
	t.Map.Store(key, value)
}

func (t *TypedSyncMap[K, V]) LoadOrStore(key K, value V) (actual V, loaded bool) {
	v, loaded := t.Map.LoadOrStore(key, value)
	return v.(V), loaded
}

func (t *TypedSyncMap[K, V]) LoadAndDelete(key K) (value V, loaded bool) {
	v, loaded := t.Map.LoadAndDelete(key)
	if loaded {
		return v.(V), loaded
	}

	var nilV V
	return nilV, loaded
}

func (t *TypedSyncMap[K, V]) Delete(key K) {
	t.Map.Delete(key)
}

func (t *TypedSyncMap[K, V]) Range(f func(key K, value V) (shouldContinue bool)) {
	t.Map.Range(func(key, value any) bool {
		return f(key.(K), value.(V))
	})
}
