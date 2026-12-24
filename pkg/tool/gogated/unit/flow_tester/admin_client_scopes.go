package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
)

func (o *Tester) AdminClientScopes() string {
	o.t.Helper()
	rows, e := o.server.Store().ListClients(o.t.Context())
	assert.NoError(o.t, e)

	for _, row := range rows {
		if row.Identifier == constant.FixtureAdminClient {
			return row.Scopes
		}
	}

	o.t.Fatal("no seeded admin client")

	return ""
}
