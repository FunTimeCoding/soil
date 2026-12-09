package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
)

func (o *Tester) FinishPasskeyEnrolment(
	page *http.Cookie,
	enrolment *http.Cookie,
	name string,
	response []byte,
) (int, string) {
	o.t.Helper()
	result := o.Exchange(
		o.Target(constant.PasskeyEnrolmentFinishPath).
			WithParameter(constant.PasskeyNameField, name).
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, response).
			WithCookie(page).
			WithCookie(enrolment),
	)
	defer errors.PanicClose(result.Body)
	body, e := io.ReadAll(result.Body)
	assert.FatalOnError(o.t, e)

	return result.StatusCode, string(body)
}
