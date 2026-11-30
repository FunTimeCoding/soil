package goquery

import (
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/terminal"
	"path/filepath"
)

func compareSnapshot(
	t *terminal.Terminal,
	home string,
	path string,
	body string,
) int {
	stored := snapshotPath(home, path, false)

	if !system.FileExists(stored) {
		t.Exitf(
			"no snapshot of %s - take one with --snapshot before editing\n",
			path,
		)
	}

	return compareWords(
		t,
		system.MustReadFile(filepath.Dir(stored), filepath.Base(stored)),
		body,
	)
}
