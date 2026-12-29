package store

import (
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_change"
	"gorm.io/gorm"
)

func applyRaidChange(
	y *gorm.DB,
	c *raid_change.Change,
) error {
	if c.Identifier == 0 {
		r := raid.Stub()
		r.Name = c.Name
		r.Date = c.Date
		r.Automatic = true
		r.Running = c.Running

		if e := y.Create(r).Error; e != nil {
			return e
		}

		c.Identifier = r.Identifier
	} else if e := y.Model(raid.Stub()).
		Where("id = ? AND automatic", c.Identifier).
		Updates(
			map[string]any{
				"name":    c.Name,
				"date":    c.Date,
				"running": c.Running,
			},
		).Error; e != nil {
		return e
	}

	if e := y.Model(fight.Stub()).
		Where(
			"raid_id = ? AND filename NOT IN ?",
			c.Identifier,
			c.Filenames,
		).
		Update("raid_id", nil).Error; e != nil {
		return e
	}

	return y.Model(fight.Stub()).
		Where("filename IN ?", c.Filenames).
		Where(constant.FreeFight).
		Update("raid_id", c.Identifier).Error
}
