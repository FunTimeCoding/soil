package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
	"testing"
	"time"
)

func TestMigrationKeepsWhitelistCreateTime(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	moment := time.Date(2026, 12, 22, 21, 0, 0, 0, time.UTC)
	w := whitelist_entry.Stub()
	w.Domain = "alfa.example"
	w.CreateTime = moment
	assert.NoError(t, m.Create(w).Error)
	assert.NoError(
		t,
		m.Migrator().RenameColumn(
			w,
			constant.CreateTimeColumn,
			constant.FormerCreateTimeColumn,
		),
	)
	migrate.AutoMigrate(m)
	read := whitelist_entry.Stub()
	assert.NoError(t, m.First(read, w.Identifier).Error)
	assert.True(t, read.CreateTime.Equal(moment))
	assert.False(t, m.Migrator().HasColumn(w, constant.FormerCreateTimeColumn))
}

func TestWhitelistCreateTimeFillsWhenUnset(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	w := whitelist_entry.Stub()
	w.Domain = "alfa.example"
	assert.NoError(t, m.Create(w).Error)
	assert.False(t, w.CreateTime.IsZero())
}
