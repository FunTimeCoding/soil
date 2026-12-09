package store

import (
	"encoding/base64"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/passkey_handle"
)

func (s *Store) PasskeyOwner(
	domain string,
	handle []byte,
) (string, error) {
	var row passkey_handle.PasskeyHandle

	if e := relational.FetchOne(
		s.mapper.Where("domain = ? AND handle = ?", domain, handle),
		&row,
		constant.PasskeyHandleKind,
		base64.RawURLEncoding.EncodeToString(handle),
	); e != nil {
		return "", e
	}

	return row.UserIdentifier, nil
}
