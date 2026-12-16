package basic

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/jellyfin/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/header"
)

func New(
	base *locator.Locator,
	token string,
) *Client {
	return &Client{
		requester: requester.New(base).
			WithAuthorizer(
				header.New(
					webConstant.AuthorizationHeader,
					fmt.Sprintf(constant.TokenFormat, token),
				),
			).
			WithSubject("jellyfin"),
	}
}
