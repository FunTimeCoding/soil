package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"gorm.io/gorm"
	"time"
)

func (s *Store) SweepCallsignRelease(x context.Context, cutoff time.Time) ([]session.Session, error) {
	var sessions []session.Session
	e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			if f := t.
				Where(
					"callsign IS NOT NULL AND callsign != '' AND last_seen < ?",
					cutoff,
				).
				Find(&sessions).Error; f != nil {
				return f
			}

			for _, v := range sessions {
				if g := t.Model(session.Stub()).
					Where("callsign = ?", v.CallsignValue()).
					Update(constant.Callsign, nil).Error; g != nil {
					return g
				}
			}

			return nil
		},
	)

	if e != nil {
		return nil, e
	}

	return sessions, nil
}
