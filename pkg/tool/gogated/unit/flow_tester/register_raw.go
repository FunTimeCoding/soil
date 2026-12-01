package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) RegisterRaw(body map[string]any) int {
	o.t.Helper()
	encoded, e := json.Marshal(body)
	assert.FatalOnError(o.t, e)
	r := o.Exchange(
		o.Target("/register").
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, encoded),
	)
	errors.PanicClose(r.Body)

	return r.StatusCode
}
