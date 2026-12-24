package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/relational"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"gorm.io/gorm"
)

func (s *Store) CreateRaid(x context.Context, filenames []string) (uint, error) {
	var result uint
	e := relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(y *gorm.DB) error {
			var first fight.Fight

			if e := y.Where("filename IN ?", filenames).
				Order("timestamp ASC").
				First(&first).Error; e != nil {
				return e
			}

			r := raid.Stub()
			r.Name = fmt.Sprintf(
				"Raid %s",
				first.Timestamp.Format(timeConstant.DateYear),
			)
			r.Date = first.Timestamp

			if e := y.Create(r).Error; e != nil {
				return e
			}

			result = r.Identifier

			return y.Model(fight.Stub()).
				Where("filename IN ?", filenames).
				Update("raid_id", r.Identifier).Error
		},
	)

	return result, e
}
