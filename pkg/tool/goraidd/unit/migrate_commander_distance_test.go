package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/migrate"
	"testing"
)

func TestMigrationKeepsCommanderDistance(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := player_fight_statistic.Stub()
	s.Account = "alfa.1234"
	s.CommanderDistance = 420.5
	assert.NoError(t, m.Create(s).Error)
	assert.NoError(
		t,
		m.Migrator().RenameColumn(
			s,
			constant.CommanderDistanceColumn,
			constant.FormerCommanderDistanceColumn,
		),
	)
	migrate.AutoMigrate(m)
	read := player_fight_statistic.Stub()
	assert.NoError(t, m.First(read, s.Identifier).Error)
	assert.Float(t, 420.5, read.CommanderDistance)
	assert.False(
		t,
		m.Migrator().HasColumn(s, constant.FormerCommanderDistanceColumn),
	)
}
