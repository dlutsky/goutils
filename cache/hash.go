package cache

type Hash[K comparable] func(key K) uint64
