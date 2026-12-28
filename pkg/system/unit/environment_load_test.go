package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSetsEachNamedValue(t *testing.T) {
	t.Setenv("ALFA_LOAD", "")
	t.Setenv("BRAVO_LOAD", "")
	path := filepath.Join(t.TempDir(), "alfa.env")
	system.WriteFile(
		path,
		[]byte("# note\r\n\r\nALFA_LOAD=one=two\r\nBRAVO_LOAD=three four\r\n"),
		0o600,
	)
	assert.NoError(t, environment.Load(path))
	assert.String(t, "one=two", os.Getenv("ALFA_LOAD"))
	assert.String(t, "three four", os.Getenv("BRAVO_LOAD"))
}

func TestLoadWithoutFileChangesNothing(t *testing.T) {
	assert.NoError(
		t,
		environment.Load(filepath.Join(t.TempDir(), "missing.env")),
	)
}

func TestLoadNamesLineButNotItsContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alfa.env")
	system.WriteFile(path, []byte("CHARLIE_LOAD=x\nsecret\n"), 0o600)
	t.Setenv("CHARLIE_LOAD", "")
	e := environment.Load(path)
	assert.Error(t, e)
	assert.StringContains(t, "line 2", e.Error())
	assert.False(t, strings.Contains(e.Error(), "secret"))
}
