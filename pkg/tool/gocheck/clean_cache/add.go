package clean_cache

import "github.com/funtimecoding/soil/pkg/tool/gocheck/constant"

func (c *Cache) Add(key string) {
	c.snapshot.Mark(constant.CleanMarks, key)
}
