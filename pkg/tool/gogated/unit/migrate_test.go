package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gogated/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"github.com/funtimecoding/soil/pkg/tool/gogated/store"
	"github.com/funtimecoding/soil/pkg/tool/gogated/unit/request_tester"
	"testing"
)

func TestTokenTableBeforeAudienceColumnEmptied(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	assert.FatalOnError(
		t,
		m.Exec("CREATE TABLE refresh_token (signature TEXT PRIMARY KEY)").Error,
	)
	assert.FatalOnError(
		t,
		m.Exec("INSERT INTO refresh_token (signature) VALUES ('stale')").Error,
	)
	migrate.AutoMigrate(m)
	var rows []refresh_token.RefreshToken
	assert.FatalOnError(t, m.Find(&rows).Error)
	assert.Count(t, 0, rows)
}

func TestTokenTableWithAudienceColumnKept(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	assert.FatalOnError(
		t,
		store.New(m).CreateRefreshTokenSession(
			t.Context(),
			"refresh",
			"access",
			request_tester.New("request", "alfa"),
		),
	)
	migrate.AutoMigrate(m)
	var rows []refresh_token.RefreshToken
	assert.FatalOnError(t, m.Find(&rows).Error)
	assert.Count(t, 1, rows)
}
