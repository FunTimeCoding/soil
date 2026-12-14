package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"time"
)

func (t *Tester) Entry(
	subdirectory string,
	name string,
	age time.Duration,
) string {
	t.t.Helper()
	directory := filepath.Join(t.Directory, subdirectory)
	assert.FatalOnError(t.t, os.MkdirAll(directory, 0o755))
	result := filepath.Join(directory, name)
	assert.FatalOnError(t.t, os.WriteFile(result, []byte(name), 0o644))
	t.backdate(result, age)

	return result
}
