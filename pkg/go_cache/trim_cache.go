package go_cache

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	"path/filepath"
	"time"
)

func (c *Cache) trimCache(
	x context.Context,
	cutoff time.Time,
) *removal.Tally {
	result := removal.New()

	for i := range constant.SubdirectoryCount {
		if x.Err() != nil {
			break
		}

		trimSubdirectory(
			filepath.Join(
				c.directory,
				fmt.Sprintf(constant.SubdirectoryForm, i),
			),
			cutoff,
			result,
		)
	}

	return result
}
