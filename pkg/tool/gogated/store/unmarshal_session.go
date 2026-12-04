package store

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"github.com/ory/fosite"
)

func unmarshalSession(
	s string,
	e fosite.Session,
) fosite.Session {
	if s == "" {
		return e
	}

	if e == nil {
		e = token_session.Stub()
	}

	errors.PanicOnError(json.Unmarshal([]byte(s), e))

	return e
}
