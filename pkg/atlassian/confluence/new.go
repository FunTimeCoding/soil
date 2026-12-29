package confluence

import (
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	host string,
	user string,
	token string,
	o ...Option,
) *Client {
	errors.ExitMissing(host, "host")
	errors.ExitMissing(user, "user")
	errors.ExitMissing(token, "token")
	result := &Client{host: host}

	for _, f := range o {
		f(result)
	}

	if result.base == nil {
		result.base = locator.New(result.host)
	}

	result.basic = basic.New(result.base, user, token)

	return result
}
