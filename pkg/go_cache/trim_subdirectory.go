package go_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func trimSubdirectory(
	subdirectory string,
	cutoff time.Time,
	t *removal.Tally,
) {
	entries, e := os.ReadDir(subdirectory)

	if os.IsNotExist(e) {
		return
	}

	if e != nil {
		t.Fail(e)

		return
	}

	for _, entry := range entries {
		n := entry.Name()

		if !strings.HasSuffix(n, constant.ActionSuffix) &&
			!strings.HasSuffix(n, constant.OutputSuffix) {
			continue
		}

		t.Add(removal.Stale(filepath.Join(subdirectory, n), cutoff))
	}
}
