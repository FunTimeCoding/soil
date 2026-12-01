package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (o *Tester) ExchangeCode(
	clientIdentifier string,
	clientSecret string,
	a *result.Authorize,
) *result.Token {
	o.t.Helper()
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {a.Code},
		"redirect_uri":  {a.RedirectLocator},
		"client_id":     {clientIdentifier},
		"client_secret": {clientSecret},
		"code_verifier": {a.CodeVerifier},
	}
	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	defer errors.PanicClose(r.Body)

	if r.StatusCode != 200 {
		o.t.Fatalf(
			"token exchange failed: %d: %s",
			r.StatusCode,
			system.ReadAll(r.Body),
		)
	}

	var result result.Token
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&result))

	return &result
}
