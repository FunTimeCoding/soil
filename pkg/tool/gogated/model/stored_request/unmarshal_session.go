package stored_request

import (
	"authelia.com/provider/oauth2"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
)

func unmarshalSession(
	s string,
	e oauth2.Session,
) (oauth2.Session, error) {
	if s == "" {
		return e, nil
	}

	if e == nil {
		e = token_session.Stub()
	}

	return e, json.Unmarshal([]byte(s), e)
}
