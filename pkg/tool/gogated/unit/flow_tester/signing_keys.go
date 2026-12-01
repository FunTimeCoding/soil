package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/response"
)

func (o *Tester) SigningKeys() *response.SigningKeySet {
	o.t.Helper()
	r := o.Exchange(o.Target("/jwks"))
	defer errors.PanicClose(r.Body)
	assert.Integer(o.t, 200, r.StatusCode)
	var keys response.SigningKeySet
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&keys))

	return &keys
}
