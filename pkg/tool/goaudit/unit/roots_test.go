package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goaudit"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"os"
	"path/filepath"
	"testing"
)

func TestRootsDefaultModuleRoot(t *testing.T) {
	d := t.TempDir()
	assert.FatalOnError(t, os.Mkdir(filepath.Join(d, ".git"), 0o755))
	assert.FatalOnError(
		t,
		os.WriteFile(filepath.Join(d, "go.mod"), []byte("module alfa\n"), 0o644),
	)
	r, e := goaudit.Roots(nil, d)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{d}, r)
}

func TestRootsRelativeArgumentResolved(t *testing.T) {
	d := t.TempDir()
	assert.FatalOnError(
		t,
		os.Mkdir(filepath.Join(d, constant.FixtureAlfaRoot), 0o755),
	)
	r, e := goaudit.Roots([]string{constant.FixtureAlfaRoot}, d)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{filepath.Join(d, "alfa")}, r)
}

func TestRootsMissingArgumentFails(t *testing.T) {
	_, e := goaudit.Roots([]string{constant.FixtureBravoRoot}, t.TempDir())
	assert.True(t, validation.Is(e))
}
