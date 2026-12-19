package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
)

func (o *Tester) StoredAccessAudiences() []string {
	o.t.Helper()
	var rows []access_token.AccessToken
	assert.FatalOnError(
		o.t,
		o.server.Database().Order(constant.CreateTimeColumn).Find(&rows).Error,
	)
	var result []string

	for _, row := range rows {
		result = append(result, row.GrantedAudiences)
	}

	return result
}
