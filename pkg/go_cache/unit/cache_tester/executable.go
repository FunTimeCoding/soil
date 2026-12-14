package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"time"
)

func (t *Tester) Executable(
	subdirectory string,
	name string,
	age time.Duration,
) string {
	t.t.Helper()
	result := filepath.Join(t.Directory, subdirectory, name)
	assert.FatalOnError(t.t, os.MkdirAll(result, 0o755))
	assert.FatalOnError(
		t.t,
		os.WriteFile(filepath.Join(result, name), []byte(name), 0o755),
	)
	t.backdate(result, age)

	return result
}
