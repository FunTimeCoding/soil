package module_cache

import "context"

func (c *Cache) Trim(x context.Context) []error {
	code, modules, e := c.used()

	if e != nil {
		return []error{e}
	}

	cutoff := c.now().Add(-c.age)
	extracted := c.trimExtracted(x, code, cutoff)
	downloads := c.trimDownloads(x, code, modules, cutoff)
	c.trimmed.Add(extracted.Size + downloads.Size)

	return append(extracted.Failures, downloads.Failures...)
}
