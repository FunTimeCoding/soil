package unit

import (
	"archive/zip"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/build"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"testing"
)

func TestArchivedProgramCarriesWindowsExtension(t *testing.T) {
	for target, name := range map[string]string{
		"windows-amd64": "alfa.exe",
		"linux-amd64":   "alfa",
	} {
		d := t.TempDir()
		path := filepath.Join(d, "tmp", "alfa", target)
		system.EnsurePathExists(path)
		system.WriteFile(filepath.Join(path, "alfa"), []byte("b"), 0o700)
		assert.Strings(t, []string{"alfa"}, build.OutputDirectories(d))
		build.Archive(d, "alfa", target)
		r, e := zip.OpenReader(build.GuessArchivePath(d, "alfa", target))
		assert.NoError(t, e)
		defer errors.PanicClose(r)
		assert.Count(t, 1, r.File)
		assert.String(t, name, r.File[0].Name)
	}
}
