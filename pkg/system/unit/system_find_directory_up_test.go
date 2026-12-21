package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"os"
	"path/filepath"
	"testing"
)

func TestFindDirectoryUp(t *testing.T) {
	root := t.TempDir()
	assert.NoError(t, os.MkdirAll(filepath.Join(root, ".git"), 0755))
	nested := filepath.Join(root, "alfa", "bravo")
	assert.NoError(t, os.MkdirAll(nested, 0755))
	assert.String(t, root, system.FindDirectoryUp(nested, ".git"))
	assert.String(t, "", system.FindDirectoryUp(nested, "absent.marker"))
}

func TestFindDirectoryUpRelative(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "alfa", "bravo")
	assert.NoError(t, os.MkdirAll(nested, 0755))
	assert.NoError(t, os.MkdirAll(filepath.Join(root, "alfa", ".git"), 0755))
	previous := system.WorkDirectory()
	assert.NoError(t, os.Chdir(root))

	defer func() { assert.NoError(t, os.Chdir(previous)) }()
	assert.String(
		t,
		filepath.Join("alfa"),
		system.FindDirectoryUp(filepath.Join("alfa", "bravo"), ".git"),
	)
}
