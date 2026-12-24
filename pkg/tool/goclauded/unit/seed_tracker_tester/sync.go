package seed_tracker_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
)

func (o *Tester) Sync(files []discovered_file.File) {
	o.t.Helper()
	assert.NoError(o.t, o.Service.Sync(o.t.Context(), files))
}
