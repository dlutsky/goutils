package cache

import "testing"

const (
	offset64 = 14695981039346656037
	prime64  = 1099511628211
)

func TestGetPut(t *testing.T) {
	cache := NewLRUCache[string, string](1000, sum64)
	cache.Put("key1", "value1")
	cache.Put("key2", "value2")

	v, ok := cache.Get("key1")
	if !ok {
		t.Errorf("found = %t; want true", ok)
	}
	if v != "value1" {
		t.Errorf("value = %s; want value1", v)
	}

	cache.Put("key1", "value3")
	v, ok = cache.Get("key1")
	if !ok {
		t.Errorf("found = %t; want true", ok)
	}
	if v != "value3" {
		t.Errorf("value = %s; want value3", v)
	}
}

func sum64(key string) uint64 {
	var hash uint64 = offset64
	for i := 0; i < len(key); i++ {
		hash ^= uint64(key[i])
		hash *= prime64
	}
	return hash
}
