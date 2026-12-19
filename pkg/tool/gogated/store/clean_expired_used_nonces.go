package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"time"
)

func (s *Store) CleanExpiredUsedNonces() error {
	return s.mapper.Where("expire_time < ?", time.Now()).
		Delete(used_nonce.Stub()).Error
}
