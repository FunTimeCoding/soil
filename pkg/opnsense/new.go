package opnsense

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/opnsense/basic"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func New(
	host string,
	key string,
	secret string,
	untrusted bool,
) *Client {
	errors.ExitMissing(host, "host")
	errors.ExitMissing(key, "key")
	errors.ExitMissing(secret, "secret")
	l := locator.New(host).Base(constant.Base)

	return &Client{
		basic:   basic.New(l, key, secret, untrusted),
		address: l.Address(),
	}
}
