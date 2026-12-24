package migrate

import (
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"gorm.io/gorm"
)

func renameCommanderDistanceColumn(d *gorm.DB) {
	schema.RenameColumns(
		d,
		player_fight_statistic.Stub(),
		map[string]string{
			constant.FormerCommanderDistanceColumn: constant.CommanderDistanceColumn,
		},
	)
}
