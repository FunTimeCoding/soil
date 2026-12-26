package stored_request

import (
	"authelia.com/provider/oauth2"
	"encoding/json"
)

func marshalSession(s oauth2.Session) (string, error) {
	b, e := json.Marshal(s)

	return string(b), e
}
