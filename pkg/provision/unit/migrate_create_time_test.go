package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"testing"
	"time"
)

func TestMigrationKeepsRunCreateTime(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	moment := time.Date(2026, 12, 22, 21, 0, 0, 0, time.UTC)
	r := run.Stub()
	r.CreateTime = moment
	r.Status = "alfa"
	assert.NoError(t, m.Table("runs").Create(r).Error)
	assert.NoError(
		t,
		m.Table("runs").Migrator().RenameColumn(
			run.Stub(),
			constant.CreateTimeColumn,
			constant.FormerCreateTimeColumn,
		),
	)
	migrate.AutoMigrate(m, "runs")
	read := run.Stub()
	assert.NoError(t, m.Table("runs").First(read, r.Identifier).Error)
	assert.True(t, read.CreateTime.Equal(moment))
	assert.False(
		t,
		m.Table("runs").Migrator().HasColumn(
			run.Stub(),
			constant.FormerCreateTimeColumn,
		),
	)
}

func TestMigrationKeepsPauseStart(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigratePause(m, "pauses")
	moment := time.Date(2026, 12, 22, 21, 0, 0, 0, time.UTC)
	p := pause.Stub()
	p.Start = moment
	p.Reason = "alfa"
	assert.NoError(t, m.Table("pauses").Create(p).Error)
	assert.NoError(
		t,
		m.Table("pauses").Migrator().RenameColumn(
			pause.Stub(),
			constant.StartColumn,
			constant.FormerCreateTimeColumn,
		),
	)
	migrate.AutoMigratePause(m, "pauses")
	read := pause.Stub()
	assert.NoError(t, m.Table("pauses").First(read, p.Identifier).Error)
	assert.True(t, read.Start.Equal(moment))
	assert.False(
		t,
		m.Table("pauses").Migrator().HasColumn(
			pause.Stub(),
			constant.FormerCreateTimeColumn,
		),
	)
}

func TestRunCreateTimeFillsWhenUnset(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m, "runs")
	r := run.Stub()
	r.Status = "alfa"
	assert.NoError(t, m.Table("runs").Create(r).Error)
	assert.False(t, r.CreateTime.IsZero())
}

func TestPauseStartFillsWhenUnset(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigratePause(m, "pauses")
	p := pause.Stub()
	p.Reason = "alfa"
	assert.NoError(t, m.Table("pauses").Create(p).Error)
	assert.False(t, p.Start.IsZero())
}
