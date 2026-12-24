package module_cache

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"io/fs"
	"path/filepath"
	"strings"
	"time"
)

func (c *Cache) trimExtracted(
	x context.Context,
	code map[string]bool,
	cutoff time.Time,
) *removal.Tally {
	result := removal.New()
	cache := filepath.Join(c.directory, constant.CacheFolder)
	e := filepath.WalkDir(
		c.directory,
		func(
			path string,
			d fs.DirEntry,
			f error,
		) error {
			if f != nil {
				return f
			}

			if x.Err() != nil {
				return x.Err()
			}

			if path == cache {
				return filepath.SkipDir
			}

			if !d.IsDir() || !strings.Contains(d.Name(), stringsConstant.Arobase) {
				return nil
			}

			if r, g := filepath.Rel(c.directory, path); g == nil &&
				!code[filepath.ToSlash(r)] {
				result.Add(removal.Stale(path, cutoff))
			}

			return filepath.SkipDir
		},
	)

	if e != nil {
		result.Fail(e)
	}

	return result
}
