package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/authorization/actor"
	"testing"
)

func TestTypedUserBecomesSession(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })

	for _, statement := range []string{
		"CREATE TABLE maintenance_log_entries (id integer PRIMARY KEY AUTOINCREMENT, timestamp datetime NOT NULL, action text NOT NULL, user text NOT NULL, system text, service text, description text, created_at datetime, updated_at datetime)",
		"INSERT INTO maintenance_log_entries (timestamp, action, user) VALUES (CURRENT_TIMESTAMP, 'restart', 'alfa')",
	} {
		assert.FatalOnError(t, m.Exec(statement).Error)
	}

	migrate.AutoMigrate(m)
	migrate.AutoMigrate(m)
	var rows []*entry.Entry
	assert.FatalOnError(t, m.Find(&rows).Error)
	assert.Count(t, 1, rows)
	assert.Any(t, *actor.NewSession("alfa"), rows[0].Actor)
	assert.False(t, m.Migrator().HasColumn(entry.Stub(), constant.UserColumn))
}
