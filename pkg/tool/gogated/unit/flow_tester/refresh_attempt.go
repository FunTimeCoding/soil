package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (o *Tester) RefreshAttempt(
	clientIdentifier string,
	clientSecret string,
	refreshToken string,
) (int, string) {
	o.t.Helper()
	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(
					url.Values{
						"grant_type":    {"refresh_token"},
						"refresh_token": {refreshToken},
						"client_id":     {clientIdentifier},
						"client_secret": {clientSecret},
					}.Encode(),
				),
			),
	)
	defer errors.PanicClose(r.Body)
	var answer Refusal
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&answer))

	return r.StatusCode, answer.Error
}
