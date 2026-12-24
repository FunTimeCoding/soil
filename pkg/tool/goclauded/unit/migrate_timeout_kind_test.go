package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"testing"
)

func TestMigrationKeepsSessionTimeoutKind(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := session.Stub()
	s.Identifier = "alfa"
	s.TimeoutKind = constant.InactivityTimeout
	assert.NoError(t, m.Create(s).Error)
	assert.NoError(
		t,
		m.Migrator().RenameColumn(
			s,
			constant.TimeoutKindColumn,
			constant.OldTimeoutKindColumn,
		),
	)
	migrate.AutoMigrate(m)
	var read session.Session
	assert.NoError(t, m.First(&read, "identifier = ?", "alfa").Error)
	assert.String(t, "inactivity_timeout", read.TimeoutKind)
	assert.False(t, m.Migrator().HasColumn(s, constant.OldTimeoutKindColumn))
}
