package lifetime_cache

import "time"

func New[V any](
	lifetime time.Duration,
	clock func() time.Time,
) *Cache[V] {
	return &Cache[V]{
		lifetime: lifetime,
		clock:    clock,
		entries:  make(map[string]*entry[V]),
	}
}
