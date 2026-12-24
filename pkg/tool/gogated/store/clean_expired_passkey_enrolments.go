package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"time"
)

func (s *Store) CleanExpiredPasskeyEnrolments(x context.Context) error {
	cutoff := time.Now().Add(-constant.PasskeyEnrolmentLifetime)

	return s.database(x).Where("create_time < ?", cutoff).
		Delete(passkey_enrolment.Stub()).Error
}
