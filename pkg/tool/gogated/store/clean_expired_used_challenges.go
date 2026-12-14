package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_challenge"
	"time"
)

func (s *Store) CleanExpiredUsedChallenges() error {
	return s.mapper.Where("expires_at < ?", time.Now()).
		Delete(used_challenge.Stub()).Error
}
