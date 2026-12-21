package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"gorm.io/gorm"
)

func New(m *gorm.DB) *Store {
	errors.Panic(m.AutoMigrate(raid.Stub()))
	errors.Panic(m.AutoMigrate(fight.Stub()))
	errors.Panic(m.AutoMigrate(player_fight_statistic.Stub()))

	return &Store{mapper: m}
}
