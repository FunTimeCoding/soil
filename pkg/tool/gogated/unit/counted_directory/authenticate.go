package counted_directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/directory/types/entry"
)

func (c *Directory) Authenticate(
	x context.Context,
	account string,
	password string,
) (*entry.Entry, error) {
	c.Authentications++

	return c.Client.Authenticate(x, account, password)
}
