package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/migrate"
	"testing"
)

func TestModelContextBindingColumnDropped(t *testing.T) {
	m := lite.NewMemory()
	migrate.AutoMigrate(m)
	assert.FatalOnError(
		t,
		m.Exec("ALTER TABLE session ADD COLUMN model_context_session TEXT").Error,
	)
	assert.True(
		t,
		lite.ColumnExists(
			m,
			constant.SessionTable,
			constant.ModelContextSessionColumn,
		),
	)
	migrate.AutoMigrate(m)
	assert.False(
		t,
		lite.ColumnExists(
			m,
			constant.SessionTable,
			constant.ModelContextSessionColumn,
		),
	)
}
