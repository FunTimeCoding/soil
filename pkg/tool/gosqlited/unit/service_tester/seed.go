package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/constant"
	"os"
)

func (o *Tester) seed(name string) {
	o.t.Helper()
	assert.FatalOnError(o.t, os.WriteFile(o.Path(name), nil, 0o600))
	o.Exec(name, constant.FixtureSchema...)
}
