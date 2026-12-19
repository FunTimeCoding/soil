package store

import (
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/model/user"
	"github.com/funtimecoding/soil/pkg/web/authorization/signed_user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"gorm.io/gorm/clause"
	"time"
)

func (s *Store) Record(u *signed_user.User) error {
	return s.mapper.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{{Name: constant.KnownUserSubjectColumn}},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.KnownUserNameColumn,
					constant.KnownUserLastVisitColumn,
				},
			),
		},
	).Create(user.New(u.Subject, u.Name, time.Now())).Error
}
