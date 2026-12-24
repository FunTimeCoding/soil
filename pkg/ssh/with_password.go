package ssh

import (
	"golang.org/x/crypto/ssh"
	"io"
)

func WithPassword(password string) Option {
	return func(c *Client) {
		c.authenticate = func() (ssh.AuthMethod, io.Closer, error) {
			return ssh.Password(password), nil, nil
		}
	}
}
