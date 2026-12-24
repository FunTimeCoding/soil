package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Store) AliasedSessions(x context.Context) ([]session.Session, error) {
	var result []session.Session
	e := s.database.WithContext(x).
		Where(fmt.Sprintf("%s != ''", constant.Alias)).
		Order(constant.Alias).
		Find(&result).Error

	return result, e
}
