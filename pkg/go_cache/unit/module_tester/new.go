package module_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func New(t *testing.T) *Tester {
	t.Helper()
	result := &Tester{
		t:         t,
		Directory: t.TempDir(),
		Root:      t.TempDir(),
		Clock: clock_tester.NewAt(
			time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		),
	}
	t.Cleanup(
		func() {
			assert.FatalOnError(
				t,
				filepath.WalkDir(
					result.Directory,
					func(
						p string,
						d fs.DirEntry,
						e error,
					) error {
						if e != nil {
							return e
						}

						if d.IsDir() {
							return os.Chmod(p, 0o755)
						}

						return nil
					},
				),
			)
		},
	)
	result.Mod("module example.com/alfa\n\ngo 1.27.5\n")
	result.Sum()

	return result
}
