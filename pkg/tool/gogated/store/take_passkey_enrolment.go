package store

import (
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_enrolment"
	"time"
)

func (s *Store) TakePasskeyEnrolment(
	identifier string,
	userIdentifier string,
) (string, error) {
	var row passkey_enrolment.PasskeyEnrolment
	where := map[string]any{
		"identifier":      identifier,
		"user_identifier": userIdentifier,
	}
	found, e := relational.FindOne(s.mapper.Where(where), &row)

	if e != nil || !found {
		return "", e
	}

	r := s.mapper.Where(where).Delete(passkey_enrolment.Stub())

	if r.Error != nil || r.RowsAffected == 0 {
		return "", r.Error
	}

	if time.Since(row.CreateTime) > constant.PasskeyEnrolmentTimeToLive {
		return "", nil
	}

	return row.Challenge, nil
}
