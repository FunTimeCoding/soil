package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/model/user"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func (s *Store) Names(
	x context.Context,
	subjects ...string,
) (map[string]string, error) {
	var rows []*user.User

	if e := s.mapper.WithContext(x).Where(
		join.Empty(constant.KnownUserSubjectColumn, " IN ?"),
		subjects,
	).Find(&rows).Error; e != nil {
		return nil, e
	}

	result := make(map[string]string, len(rows))

	for _, r := range rows {
		result[r.Subject] = r.Name
	}

	return result, nil
}
