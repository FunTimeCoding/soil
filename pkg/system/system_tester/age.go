package system_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"time"
)

func (o *Tester) Age(
	directory string,
	touched time.Time,
) {
	o.t.Helper()
	entries, e := os.ReadDir(directory)
	assert.FatalOnError(o.t, e)

	for _, entry := range entries {
		assert.FatalOnError(
			o.t,
			os.Chtimes(filepath.Join(directory, entry.Name()), touched, touched),
		)
	}
}
