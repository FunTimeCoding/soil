package module_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/go_cache/constant"
	"os"
	"path/filepath"
	"time"
)

func (t *Tester) Download(
	relative string,
	age time.Duration,
) string {
	t.t.Helper()
	result := filepath.Join(
		t.Directory,
		constant.CacheFolder,
		constant.DownloadFolder,
		relative,
	)
	assert.FatalOnError(t.t, os.MkdirAll(filepath.Dir(result), 0o755))
	assert.FatalOnError(t.t, os.WriteFile(result, []byte(relative), 0o644))
	instant := t.Clock.Now().Add(-age)
	assert.FatalOnError(t.t, os.Chtimes(result, instant, instant))

	return result
}
