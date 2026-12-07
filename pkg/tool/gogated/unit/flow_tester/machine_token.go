package flow_tester

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/register_client"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/response"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
)

func (o *Tester) MachineToken(
	c *register_client.Response,
	audience string,
) (int, string) {
	o.t.Helper()
	form := url.Values{
		"grant_type":                          {constant.GrantClientCredentials},
		webConstant.ClientIdentifierParameter: {c.ClientIdentifier},
		"client_secret":                       {c.ClientSecret},
	}

	if audience != "" {
		form.Set("audience", audience)
	}

	r := o.Exchange(
		o.Target("/token").
			WithMethod(http.MethodPost).
			WithBody(webConstant.FormEncoded, []byte(form.Encode())),
	)
	defer errors.PanicClose(r.Body)

	if r.StatusCode != http.StatusOK {
		return r.StatusCode, ""
	}

	var body response.Token
	assert.FatalOnError(o.t, json.NewDecoder(r.Body).Decode(&body))

	return r.StatusCode, body.AccessToken
}
