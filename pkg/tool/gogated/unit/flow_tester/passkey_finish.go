package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
)

func (o *Tester) PasskeyFinish(
	login *http.Cookie,
	response []byte,
) (int, string, string) {
	o.t.Helper()
	result := o.Exchange(
		o.Target(constant.PasskeyFinishPath).
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						constant.PasskeyCredentialField: {string(response)},
					}.Encode(),
				),
			).
			WithCookie(login),
	)
	defer errors.PanicClose(result.Body)
	body, e := io.ReadAll(result.Body)
	assert.FatalOnError(o.t, e)

	return result.StatusCode, result.Header.Get("Location"), string(body)
}
