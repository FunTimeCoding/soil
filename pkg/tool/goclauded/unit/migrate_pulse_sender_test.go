package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"testing"
)

func TestMigrationKeepsPulseSender(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := session.Stub()
	s.Identifier = "alfa"
	assert.NoError(t, m.Create(s).Error)
	p := pulse.New("alfa", "Bravo", "charlie")
	assert.NoError(t, m.Create(p).Error)
	assert.NoError(
		t,
		m.Migrator().RenameColumn(
			p,
			constant.SenderColumn,
			constant.OldSenderColumn,
		),
	)
	migrate.AutoMigrate(m)
	var read pulse.Pulse
	assert.NoError(t, m.First(&read, "session_identifier = ?", "alfa").Error)
	assert.String(t, "Bravo", read.Sender)
	assert.False(t, m.Migrator().HasColumn(p, constant.OldSenderColumn))
}
