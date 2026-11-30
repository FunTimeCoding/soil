package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"os"
	"path/filepath"
	"testing"
)

func TestRootFlagResolvedAgainstWorkDirectory(t *testing.T) {
	d := t.TempDir()
	root, work, e := lint.Root(constant.FixtureRootName, d)
	assert.FatalOnError(t, e)
	assert.String(t, filepath.Join(d, "alfa"), root)
	assert.String(t, filepath.Join(d, "alfa"), work)
}

func TestRootFromRepository(t *testing.T) {
	d := t.TempDir()
	assert.FatalOnError(t, os.Mkdir(filepath.Join(d, ".git"), 0o755))
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(d, "go.mod"), []byte("module alfa\n"), 0o644),
	)
	root, work, e := lint.Root("", d)
	assert.FatalOnError(t, e)
	assert.String(t, d, root)
	assert.String(t, d, work)
}
