package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (o *Tester) Register(redirectLocators []string) *register.Response {
	o.t.Helper()
	body, e := json.Marshal(
		map[string]any{
			"redirect_uris": redirectLocators,
			"grant_types": []string{
				"authorization_code",
				"refresh_token",
			},
			"response_types":             []string{"code"},
			"scope":                      "openid offline",
			"token_endpoint_auth_method": "client_secret_post",
		},
	)
	assert.FatalOnError(o.t, e)
	r := o.Exchange(
		o.Target("/register").
			WithMethod(http.MethodPost).
			WithBody(webConstant.Object, body),
	)
	defer errors.PanicClose(r.Body)
	assert.Integer(o.t, 201, r.StatusCode)
	var result register.Response
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&result))

	return &result
}
