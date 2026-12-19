package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"testing"
	"time"
)

func TestMigrationKeepsCreateTimeAndDropsUpdate(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE maintenance_log_entries (id integer PRIMARY KEY AUTOINCREMENT, timestamp datetime NOT NULL, action text NOT NULL, actor text, actor_kind text, created_at datetime, updated_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO maintenance_log_entries (timestamp, action, actor, actor_kind, created_at, updated_at) VALUES ('2026-01-01 03:04:05+00:00', 'restart', 'alfa', 'session', '2026-01-02 03:04:05+00:00', '2026-01-03 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v entry.Entry
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.CreateTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(entry.Stub(), constant.OldCreateTimeColumn),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(entry.Stub(), constant.DroppedUpdateColumn),
	)
}
