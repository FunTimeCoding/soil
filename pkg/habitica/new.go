package habitica

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/habitica/basic"
	"github.com/funtimecoding/soil/pkg/habitica/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	l *locator.Locator,
	userIdentifier string,
	token string,
) *Client {
	errors.ExitMissing(userIdentifier, "user")
	errors.ExitMissing(token, "token")

	return &Client{
		basic: basic.New(l.Base(constant.Base), userIdentifier, token),
	}
}
