package flow_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/go-webauthn/webauthn/protocol"
	"io"
	"net/http"
)

func (o *Tester) PasskeyEnrolment(page *http.Cookie) (string, *http.Cookie) {
	o.t.Helper()
	response := o.Exchange(
		o.Target(constant.PasskeyEnrolmentBeginPath).
			WithMethod(http.MethodPost).
			WithCookie(page),
	)
	defer errors.PanicClose(response.Body)
	assert.Integer(o.t, http.StatusOK, response.StatusCode)
	b, e := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, e)
	var result protocol.CredentialCreation
	notation.MustDecodeBytes(b, &result, false)
	enrolment := findCookie(response, constant.PasskeyEnrolmentCookie)

	if enrolment == nil {
		o.t.Fatal("no enrolment cookie returned")
	}

	return result.Response.Challenge.String(), enrolment
}
