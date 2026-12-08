package clean_cache

import "github.com/funtimecoding/soil/pkg/tool/gocheck/constant"

func (c *Cache) Holds(key string) bool {
	return c.snapshot.Marked(constant.CleanMarks, key)
}
