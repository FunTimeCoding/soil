package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"time"
)

func (s *Store) CleanExpiredUsedChallenges(x context.Context) error {
	return s.database(x).Where("expire_time < ?", time.Now()).
		Delete(used_challenge.Stub()).Error
}
