package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"time"
)

func (t *Tester) Work(
	name string,
	age time.Duration,
) string {
	t.t.Helper()
	result := filepath.Join(t.Temporary, name)
	assert.FatalOnError(t.t, os.MkdirAll(result, 0o755))
	assert.FatalOnError(
		t.t,
		os.WriteFile(filepath.Join(result, name), []byte(name), 0o644),
	)
	t.backdate(result, age)

	return result
}
