package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"testing"
	"time"
)

func TestMigrationKeepsEventCreateTime(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE usage_events (id integer PRIMARY KEY, tool text NOT NULL, surface text NOT NULL, actor text NOT NULL, outcome text NOT NULL, kind text NOT NULL, created_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE INDEX idx_usage_events_created_at ON usage_events (created_at)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO usage_events (id, tool, surface, actor, outcome, kind, created_at) VALUES (1, 'alfa', 'mcp', 'bravo', 'ok', 'call', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v usage_event.Event
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.CreateTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(
			usage_event.Stub(),
			constant.OldCreateTimeColumn,
		),
	)
	assert.True(
		t,
		d.Migrator().HasIndex(usage_event.Stub(), constant.EventCreateIndex),
	)
	assert.False(
		t,
		d.Migrator().HasIndex(usage_event.Stub(), constant.OldEventCreateIndex),
	)
}
