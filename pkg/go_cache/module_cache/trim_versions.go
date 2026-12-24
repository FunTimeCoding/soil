package module_cache

import (
	"github.com/funtimecoding/soil/pkg/go_cache/removal"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"os"
	"path/filepath"
	"time"
)

func trimVersions(
	directory string,
	modulePath string,
	code map[string]bool,
	modules map[string]bool,
	cutoff time.Time,
	t *removal.Tally,
) {
	entries, e := os.ReadDir(directory)

	if e != nil {
		t.Fail(e)

		return
	}

	for _, entry := range entries {
		version, suffix, okay := versionSuffix(entry.Name())

		if !okay {
			continue
		}

		k := join.Empty(modulePath, stringsConstant.Arobase, version)

		if code[k] || modules[k] && !archive(suffix) {
			continue
		}

		t.Add(removal.Stale(filepath.Join(directory, entry.Name()), cutoff))
	}
}
