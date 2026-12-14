package go_cache

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (c *Cache) trimWork(
	x context.Context,
	cutoff time.Time,
) *removal.Tally {
	result := removal.New()
	entries, e := os.ReadDir(c.temporary)

	if e != nil {
		result.Fail(e)

		return result
	}

	for _, entry := range entries {
		if x.Err() != nil {
			break
		}

		if !entry.IsDir() ||
			!strings.HasPrefix(entry.Name(), constant.WorkPrefix) {
			continue
		}

		result.Add(
			removal.Stale(filepath.Join(c.temporary, entry.Name()), cutoff),
		)
	}

	return result
}
