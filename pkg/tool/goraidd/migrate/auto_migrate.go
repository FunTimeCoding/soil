package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameCreateTimeColumn(d)
	renameDownstateCountColumn(d)
	renameCommanderDistanceColumn(d)
	errors.Panic(
		d.AutoMigrate(raid.Stub(), fight.Stub(), player_fight_statistic.Stub()),
	)
}
