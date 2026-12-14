package go_cache

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
)

func (c *Cache) Trim(x context.Context) []error {
	now := c.now()
	entries := c.trimCache(x, now.Add(-c.age-constant.MarkInterval))
	folders := c.trimWork(x, c.workCutoff(now))
	c.logger.Structured(
		constant.LogTrim,
		constant.LogCacheEntry,
		entries.Count,
		constant.LogCacheByte,
		entries.Size,
		constant.LogWorkFolder,
		folders.Count,
		constant.LogWorkByte,
		folders.Size,
	)

	return append(entries.Failures, folders.Failures...)
}
