package time_machine_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
	"strings"
)

func (t *Tester) Arguments() string {
	t.t.Helper()
	b, e := os.ReadFile(filepath.Join(t.directory, "arguments"))
	assert.NoError(t.t, e)

	return strings.TrimSpace(string(b))
}
