package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/migrate"
	"testing"
	"time"
)

func TestMigrationKeepsRaidCreateTime(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	moment := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	r := raid.Stub()
	r.Name = "Alfa"
	r.CreateTime = moment
	assert.NoError(t, m.Create(r).Error)
	assert.NoError(
		t,
		m.Migrator().RenameColumn(
			r,
			constant.CreateTimeColumn,
			constant.FormerCreateTimeColumn,
		),
	)
	migrate.AutoMigrate(m)
	read := raid.Stub()
	assert.NoError(t, m.First(read, r.Identifier).Error)
	assert.True(t, read.CreateTime.Equal(moment))
	assert.False(t, m.Migrator().HasColumn(r, constant.FormerCreateTimeColumn))
}

func TestRaidCreateTimeFillsWhenUnset(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	r := raid.Stub()
	r.Name = "Alfa"
	assert.NoError(t, m.Create(r).Error)
	assert.False(t, r.CreateTime.IsZero())
}
