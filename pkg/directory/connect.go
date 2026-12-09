package directory

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/directory/constant"
	"github.com/funtimecoding/soil/pkg/directory/link"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/go-ldap/ldap/v3"
)

func (c *Client) connect(x context.Context) (*link.Link, error) {
	transport, e := c.transport()

	if e != nil {
		return nil, e
	}

	scheme := "ldaps"

	if c.insecure {
		scheme = "ldap"
	}

	address := fmt.Sprintf("%s://%s:%d", scheme, c.host, c.port)
	socket, f := c.dial(x, transport)

	if f != nil {
		if g := x.Err(); g != nil {
			return nil, fmt.Errorf(
				"%s dial %s: %w",
				constant.Subject,
				address,
				g,
			)
		}

		if g := connection.Classify(f); g != nil {
			return nil, g
		}

		return nil, fmt.Errorf("%s dial %s: %w", constant.Subject, address, f)
	}

	opened := ldap.NewConn(socket, !c.insecure)
	opened.Start()
	result := link.New(x, opened)

	if g := result.Bind(c.bind, c.password); g != nil {
		errors.LogClose(result)

		return nil, result.Failure(classify(g, c.bind))
	}

	return result, nil
}
