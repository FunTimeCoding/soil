package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"golang.org/x/oauth2"
)

func (c *Client) exchange(
	x context.Context,
	o *oauth2.Config,
	code string,
) *oauth2.Token {
	result, e := o.Exchange(x, code)
	errors.PanicOnError(e)

	return result
}
