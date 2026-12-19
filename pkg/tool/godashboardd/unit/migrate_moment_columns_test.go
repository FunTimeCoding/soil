package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/model/click"
	"testing"
	"time"
)

func TestMigrationKeepsClickCreateTime(t *testing.T) {
	d := lite.NewMemory()
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE TABLE clicks (id integer PRIMARY KEY, label text NOT NULL, created_at datetime)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"CREATE INDEX idx_clicks_created_at ON clicks (created_at)",
		).Error,
	)
	assert.FatalOnError(
		t,
		d.Exec(
			"INSERT INTO clicks (id, label, created_at) VALUES (1, 'alfa', '2026-01-02 03:04:05+00:00')",
		).Error,
	)
	migrate.AutoMigrate(d)
	migrate.AutoMigrate(d)
	var v click.Click
	assert.FatalOnError(t, d.First(&v).Error)
	assert.String(
		t,
		"2026-01-02 03:04:05",
		v.CreateTime.UTC().Format(time.DateTime),
	)
	assert.False(
		t,
		d.Migrator().HasColumn(click.Stub(), constant.OldCreateTimeColumn),
	)
	assert.True(
		t,
		d.Migrator().HasIndex(click.Stub(), constant.ClickCreateIndex),
	)
	assert.False(
		t,
		d.Migrator().HasIndex(click.Stub(), constant.OldClickCreateIndex),
	)
}
