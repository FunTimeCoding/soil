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

func (o *Tester) PasskeyMediation(
	login *http.Cookie,
	mediation string,
) string {
	o.t.Helper()
	response := o.Exchange(
		o.Target(constant.PasskeyBeginPath).
			WithParameter(constant.MediationParameter, mediation).
			WithMethod(http.MethodPost).
			WithCookie(login),
	)
	defer errors.PanicClose(response.Body)
	assert.Integer(o.t, http.StatusOK, response.StatusCode)
	b, e := io.ReadAll(response.Body)
	assert.FatalOnError(o.t, e)
	var result protocol.CredentialAssertion
	notation.MustDecodeBytes(b, &result, false)

	return string(result.Mediation)
}
