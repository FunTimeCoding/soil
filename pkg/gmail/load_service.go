package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gmail/constant"
	joinKeyValue "github.com/funtimecoding/soil/pkg/strings/join/key_value"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"github.com/funtimecoding/soil/pkg/system/join"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
	"strings"
)

func (c *Client) loadService(x context.Context) *gmail.Service {
	token := c.tokenFlow(x, c.credential, false)
	result, e := gmail.NewService(
		x,
		option.WithTokenSource(c.credential.TokenSource(x, token)),
	)
	errors.PanicOnError(e)
	name, _ := key_value.At(c.profile(result).EmailAddress)
	c.saveToken(
		token,
		join.Absolute(
			c.directory,
			joinKeyValue.Empty(strings.ToLower(name), constant.TokenSuffix),
		),
	)

	return result
}
