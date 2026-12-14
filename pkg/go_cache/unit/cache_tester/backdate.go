package cache_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"time"
)

func (t *Tester) backdate(
	path string,
	age time.Duration,
) {
	t.t.Helper()
	instant := t.Clock.Now().Add(-age)
	assert.FatalOnError(t.t, os.Chtimes(path, instant, instant))
}
