package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"time"
)

func (s *Store) CleanExpiredUsedChallenges() error {
	return s.mapper.Where("expire_time < ?", time.Now()).
		Delete(used_challenge.Stub()).Error
}
