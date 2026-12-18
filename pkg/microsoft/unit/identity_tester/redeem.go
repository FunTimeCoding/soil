package identity_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/microsoft/identity_server"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"net/url"
	"strings"
)

func (o *Tester) Redeem(
	r *identity_server.Registration,
	secret string,
	code string,
	verifier string,
) (int, *Reply) {
	o.t.Helper()
	response, e := o.requester.Exchange(
		o.t.Context(),
		request.Absolute(
			strings.Replace(o.Server.Issuer(), "/v2.0", "/oauth2/v2.0/token", 1),
		).
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						"grant_type":    {"authorization_code"},
						"client_id":     {r.Identifier},
						"client_secret": {secret},
						"code":          {code},
						"redirect_uri":  {r.Redirect},
						"code_verifier": {verifier},
					}.Encode(),
				),
			),
	)
	assert.FatalOnError(o.t, e)
	defer errors.PanicClose(response.Body)
	var result Reply
	assert.FatalOnError(o.t, json.NewDecoder(response.Body).Decode(&result))

	return response.StatusCode, &result
}
