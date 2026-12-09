package link

import (
	"context"
	"github.com/go-ldap/ldap/v3"
)

type Link struct {
	*ldap.Conn
	x    context.Context
	stop func() bool
}
