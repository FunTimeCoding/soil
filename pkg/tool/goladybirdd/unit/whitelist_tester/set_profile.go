package whitelist_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"os"
	"path/filepath"
)

func (o *Tester) SetProfile(profile string) {
	o.t.Helper()
	o.Profile = filepath.Join(
		profile,
		browserConstant.LadybirdStorageDirectory,
		browserConstant.LadybirdDatabaseFile,
	)
	assert.FatalOnError(o.t, os.MkdirAll(filepath.Dir(o.Profile), 0o700))
}
