package module_cache

import (
	"context"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func (c *Cache) trimDownloads(
	x context.Context,
	code map[string]bool,
	modules map[string]bool,
	cutoff time.Time,
) *removal.Tally {
	result := removal.New()
	root := filepath.Join(
		c.directory,
		constant.CacheFolder,
		constant.DownloadFolder,
	)

	if _, f := os.Stat(root); os.IsNotExist(f) {
		return result
	}

	e := filepath.WalkDir(
		root,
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

			if !d.IsDir() || d.Name() != constant.VersionFolder {
				return nil
			}

			if r, g := filepath.Rel(root, filepath.Dir(path)); g == nil {
				trimVersions(
					path,
					filepath.ToSlash(r),
					code,
					modules,
					cutoff,
					result,
				)
			}

			return filepath.SkipDir
		},
	)

	if e != nil {
		result.Fail(e)
	}

	return result
}
