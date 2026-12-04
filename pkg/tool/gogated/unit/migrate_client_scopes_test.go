package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/base"
	"testing"
)

func TestMigrationGivesOpenIdentityClientsProfileAndMail(t *testing.T) {
	s := base.New(t)
	assert.FatalOnError(
		t,
		s.Store().CreateClient(
			client.New(
				"hotel",
				"hash",
				"http://localhost/hotel",
				constant.GrantAuthorizationCode,
				constant.ResponseCode,
				"openid offline",
				false,
				constant.AuthMethodClientSecretPost,
			),
		),
	)
	assert.FatalOnError(
		t,
		s.Store().CreateClient(
			client.New(
				"india",
				"hash",
				"http://localhost/india",
				"client_credentials",
				"",
				constant.ScopeOffline,
				false,
				constant.AuthMethodClientSecretPost,
			),
		),
	)
	migrate.AutoMigrate(s.Database())
	migrate.AutoMigrate(s.Database())
	rows, e := s.Store().ListClients()
	assert.FatalOnError(t, e)
	scopes := map[string]string{}

	for _, row := range rows {
		scopes[row.Identifier] = row.Scopes
	}

	assert.String(t, "openid offline profile email", scopes["hotel"])
	assert.String(t, "offline", scopes["india"])
}
