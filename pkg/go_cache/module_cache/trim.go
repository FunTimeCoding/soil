package module_cache

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
)

func (c *Cache) Trim(x context.Context) []error {
	code, modules, e := c.used()

	if e != nil {
		return []error{e}
	}

	cutoff := c.now().Add(-c.age)
	extracted := c.trimExtracted(x, code, cutoff)
	downloads := c.trimDownloads(x, code, modules, cutoff)
	c.logger.Structured(
		constant.LogModuleTrim,
		constant.LogModuleFolder,
		extracted.Count,
		constant.LogModuleByte,
		extracted.Size,
		constant.LogDownloadFile,
		downloads.Count,
		constant.LogDownloadByte,
		downloads.Size,
	)

	return append(extracted.Failures, downloads.Failures...)
}
