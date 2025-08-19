package cache

import (
	"unsafe"
	"weak"
)

type entry[K comparable, V any] struct {
	prev, next weak.Pointer[entry[K, V]]
	key        K
	value      V
}

type LRUCache[K comparable, V any] struct {
	capacity   int
	length     int
	hashmap    map[uint64]*entry[K, V]
	head, tail weak.Pointer[entry[K, V]]
	hash       Hash[K]
}

func NewLRUCache[K comparable, V any](capacity int, hash Hash[K]) *LRUCache[K, V] {
	return &LRUCache[K, V]{
		capacity: capacity,
		hashmap:  make(map[uint64]*entry[K, V]),
		hash:     hash,
	}
}

func (c *LRUCache[K, V]) Get(key K) (V, bool) {
	hashedKey := c.hash(key)
	e, exists := c.hashmap[hashedKey]
	if !exists {
		return *new(V), false
	}
	if e.key != key {
		return *new(V), false
	}
	c.moveToHead(e)
	return e.value, true
}

func (c *LRUCache[K, V]) Put(key K, value V) {
	hashedKey := c.hash(key)
	e, exists := c.hashmap[hashedKey]
	if exists {
		e.key = key
		e.value = value
		c.moveToHead(e)
		return
	}

	e = &entry[K, V]{
		next:  c.head,
		key:   key,
		value: value,
	}

	l := int(unsafe.Sizeof(*e))
	for c.length+l > c.capacity {
		c.length -= int(unsafe.Sizeof(*c.tail.Value()))
		delete(c.hashmap, c.hash(c.tail.Value().key))
		c.tail = c.tail.Value().prev
	}
	c.hashmap[hashedKey] = e
	if c.head.Value() != nil {
		c.head.Value().prev = weak.Make(e)
		c.head = c.head.Value().prev
	} else {
		c.head = weak.Make(e)
		c.tail = weak.Make(e)
	}

	c.length += l
}

func (c *LRUCache[K, V]) Remove(key K) bool {
	hashedKey := c.hash(key)
	e, exists := c.hashmap[hashedKey]
	if !exists {
		return true
	}
	if e.key != key {
		return true
	}
	// entry is head
	if e == c.head.Value() {
		c.head = e.next
	}
	// entry is tail
	if e == c.tail.Value() {
		c.tail = e.prev
	}
	if e.prev.Value() != nil {
		e.prev.Value().next = e.next
	}
	if e.next.Value() != nil {
		e.next.Value().prev = e.prev
	}
	delete(c.hashmap, hashedKey)
	return true
}

func (c *LRUCache[K, V]) Clear() {
	c.length = 0
	clear(c.hashmap)
}

func (c *LRUCache[K, V]) Capacity() int {
	return c.capacity
}

func (c *LRUCache[K, V]) Len() int {
	return len(c.hashmap)
}

func (c *LRUCache[K, V]) moveToHead(e *entry[K, V]) {
	if e.prev.Value() != nil {
		e.prev.Value().next = e.next
	}
	if e.next.Value() != nil {
		e.next.Value().prev = e.prev
	}
	c.head.Value().prev = weak.Make(e)
	e.next = c.head
	c.head = weak.Make(e)
}
