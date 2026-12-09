package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/result"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (o *Tester) RefreshFor(
	clientIdentifier string,
	clientSecret string,
	refreshToken string,
	audience string,
) (int, *result.Token) {
	o.t.Helper()
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {clientIdentifier},
		"client_secret": {clientSecret},
		"audience":      {audience},
	}
	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	defer errors.PanicClose(r.Body)
	var answer result.Token

	if r.StatusCode == http.StatusOK {
		assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&answer))
	}

	return r.StatusCode, &answer
}
