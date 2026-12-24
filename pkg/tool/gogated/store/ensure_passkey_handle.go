package store

import (
	"context"
	"crypto/rand"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_handle"
)

func (s *Store) EnsurePasskeyHandle(
	x context.Context,
	userIdentifier string,
	domain string,
) ([]byte, error) {
	var row passkey_handle.PasskeyHandle
	found, e := relational.FindOne(
		s.database(x).Where(
			map[string]any{
				"user_identifier": userIdentifier,
				"domain":          domain,
			},
		),
		&row,
	)

	if e != nil {
		return nil, e
	}

	if found {
		return row.Handle, nil
	}

	handle := make([]byte, constant.PasskeyHandleLength)
	_, _ = rand.Read(handle)

	if f := s.database(x).Create(
		passkey_handle.New(userIdentifier, domain, handle),
	).Error; f != nil {
		return nil, f
	}

	return handle, nil
}
