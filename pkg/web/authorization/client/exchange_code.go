package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/response"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"net/http"
	"net/url"
)

func (c *Client) exchangeCode(
	x context.Context,
	code string,
	verifier string,
	callbackLocator string,
) (*response.Token, error) {
	form := url.Values{
		"grant_type":                       {"authorization_code"},
		"code":                             {code},
		"redirect_uri":                     {callbackLocator},
		constant.ClientIdentifierParameter: {c.identifier},
		"client_secret":                    {c.secret},
		"code_verifier":                    {verifier},
	}
	var result response.Token

	if e := c.requester.Notation(
		x,
		request.Absolute(c.provider.Endpoint().TokenURL).
			WithMethod(http.MethodPost).
			WithBody(constant.FormEncoded, []byte(form.Encode())),
		&result,
	); e != nil {
		return nil, e
	}

	return &result, nil
}
