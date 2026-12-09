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

func (o *Tester) PostLogin(
	login *http.Cookie,
	mail string,
	password string,
	source string,
) (int, string) {
	o.t.Helper()
	response := o.Exchange(
		o.Target("/authorize").
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						constant.MailField:     {mail},
						constant.PasswordField: {password},
						constant.SourceField:   {source},
					}.Encode(),
				),
			).
			WithCookie(login),
	)
	defer errors.PanicClose(response.Body)
	body, e := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, e)

	return response.StatusCode, string(body)
}
