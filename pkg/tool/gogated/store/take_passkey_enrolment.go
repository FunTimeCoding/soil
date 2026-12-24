package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"time"
)

func (s *Store) TakePasskeyEnrolment(
	x context.Context,
	identifier string,
	userIdentifier string,
) (string, error) {
	var row passkey_enrolment.PasskeyEnrolment
	where := map[string]any{
		"identifier":      identifier,
		"user_identifier": userIdentifier,
	}
	found, e := relational.FindOne(s.database(x).Where(where), &row)

	if e != nil || !found {
		return "", e
	}

	r := s.database(x).Where(where).Delete(passkey_enrolment.Stub())

	if r.Error != nil || r.RowsAffected == 0 {
		return "", r.Error
	}

	if time.Since(row.CreateTime) > constant.PasskeyEnrolmentLifetime {
		return "", nil
	}

	return row.Challenge, nil
}
