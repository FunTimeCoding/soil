package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDaemonClearsStaleUploadAtStart(t *testing.T) {
	o := service_tester.New(t)
	upload := filepath.Join(o.Logs, ".upload-old")
	system.WriteFile(upload, []byte("l"), 0o600)
	old := time.Now().Add(-25 * time.Hour)
	assert.NoError(t, os.Chtimes(upload, old, old))

	for _, w := range o.Daemon().Workers() {
		w.Start(t.Context())
		defer w.Close()
	}

	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) && system.FileExists(upload) {
		time.Sleep(5 * time.Millisecond)
	}

	assert.False(t, system.FileExists(upload))
}
