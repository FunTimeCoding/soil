package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (o *Tester) ExchangeCodeRaw(form url.Values) int {
	o.t.Helper()
	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	errors.PanicClose(r.Body)

	return r.StatusCode
}
