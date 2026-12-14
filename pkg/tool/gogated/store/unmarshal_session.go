package store

import (
	"authelia.com/provider/oauth2"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
)

func unmarshalSession(
	s string,
	e oauth2.Session,
) oauth2.Session {
	if s == "" {
		return e
	}

	if e == nil {
		e = token_session.Stub()
	}

	errors.PanicOnError(json.Unmarshal([]byte(s), e))

	return e
}
