package store

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"time"
)

func (s *Store) CleanExpiredPasskeyEnrolments() error {
	cutoff := time.Now().Add(-constant.PasskeyEnrolmentTimeToLive)

	return s.mapper.Where("created_at < ?", cutoff).
		Delete(passkey_enrolment.Stub()).Error
}
