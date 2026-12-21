package lifetime_cache

func (c *Cache[V]) Get(
	key string,
	build func() (V, error),
) (V, error) {
	e := c.loadOrStore(key)
	e.mutex.Lock()
	defer e.mutex.Unlock()

	if e.held && c.clock().Sub(e.built) < c.lifetime {
		return e.value, nil
	}

	v, f := build()

	if f != nil {
		if !e.held {
			c.forget(key, e)
		}

		var empty V

		return empty, f
	}

	e.value = v
	e.built = c.clock()
	e.held = true

	return v, nil
}
