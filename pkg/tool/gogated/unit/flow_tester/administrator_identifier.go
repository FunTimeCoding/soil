package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (o *Tester) AdministratorIdentifier() string {
	o.t.Helper()
	row, e := o.server.Store().UserByMail(constant.FixtureMail)
	assert.FatalOnError(o.t, e)

	return row.Identifier
}
