package store

import (
	"authelia.com/provider/oauth2"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
)

func marshalSession(s oauth2.Session) string {
	b, e := json.Marshal(s)
	errors.PanicOnError(e)

	return string(b)
}
