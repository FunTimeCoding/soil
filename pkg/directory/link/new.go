package link

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-ldap/ldap/v3"
)

func New(
	x context.Context,
	c *ldap.Conn,
) *Link {
	return &Link{
		Conn: c,
		x:    x,
		stop: context.AfterFunc(x, func() { errors.LogClose(c) }),
	}
}
