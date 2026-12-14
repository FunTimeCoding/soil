package module_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"time"
)

func (t *Tester) Extracted(
	escaped string,
	age time.Duration,
) string {
	t.t.Helper()
	result := filepath.Join(t.Directory, escaped)
	assert.FatalOnError(t.t, os.MkdirAll(result, 0o755))
	file := filepath.Join(result, "README")
	assert.FatalOnError(t.t, os.WriteFile(file, []byte(escaped), 0o444))
	assert.FatalOnError(t.t, os.Chmod(result, 0o555))
	instant := t.Clock.Now().Add(-age)
	assert.FatalOnError(t.t, os.Chtimes(result, instant, instant))

	return result
}
