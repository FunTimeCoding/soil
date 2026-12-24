package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (o *Tester) AdministratorIdentifier() string {
	o.t.Helper()
	row, e := o.server.Store().User(
		o.t.Context(),
		user_query.New().Mail(constant.FixtureMail),
	)
	assert.NoError(o.t, e)

	return row.Identifier
}
