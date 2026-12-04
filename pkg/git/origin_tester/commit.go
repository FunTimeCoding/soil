package origin_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"os"
	"path/filepath"
)

func (o *Origin) Commit(
	name string,
	content string,
) string {
	o.t.Helper()
	path := filepath.Join(o.Directory, name)
	assert.FatalOnError(o.t, os.MkdirAll(filepath.Dir(path), 0o700))
	assert.FatalOnError(o.t, os.WriteFile(path, []byte(content), 0o600))

	return o.commitAll(name)
}
