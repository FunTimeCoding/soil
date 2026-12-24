package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/used_nonce"
	"time"
)

func (s *Store) CleanExpiredUsedNonces(x context.Context) error {
	return s.database(x).Where("expire_time < ?", time.Now()).
		Delete(used_nonce.Stub()).Error
}
