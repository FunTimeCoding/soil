package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"testing"
)

func TestMigrateDropsUnusedLoginSessionColumns(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	assert.FatalOnError(
		t,
		m.Exec(
			"CREATE TABLE login_session (identifier text PRIMARY KEY, authorize_request text, user_identifier text, authenticated boolean, created_at datetime)",
		).Error,
	)
	migrate.AutoMigrate(m)
	migrate.AutoMigrate(m)
	assert.False(t, m.Migrator().HasColumn("login_session", "user_identifier"))
	assert.False(t, m.Migrator().HasColumn("login_session", "authenticated"))
	assert.True(t, m.Migrator().HasColumn("login_session", "passkey_challenge"))
}
