package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/gmail/constant"
	"github.com/funtimecoding/soil/pkg/mail_address"
	"github.com/funtimecoding/soil/pkg/strings/join/key_value"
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
	errors.Panic(e)
	name := mail_address.LocalPart(c.profile(result).EmailAddress)
	c.saveToken(
		token,
		join.Absolute(
			c.directory,
			key_value.Empty(strings.ToLower(name), constant.TokenSuffix),
		),
	)

	return result
}
