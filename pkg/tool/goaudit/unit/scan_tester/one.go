package scan_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/audit_configuration"
	"testing/fstest"
)

func (o *Tester) One(v fstest.MapFS) *scan.Service {
	o.t.Helper()
	result := scan.Services(v, "test", audit_configuration.New())
	assert.Integer(o.t, 1, len(result))

	return result[0]
}
