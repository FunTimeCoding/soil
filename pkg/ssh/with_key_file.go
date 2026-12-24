package ssh

import (
	"golang.org/x/crypto/ssh"
	"io"
)

func WithKeyFile(
	keyPath string,
	keyName string,
) Option {
	return func(c *Client) {
		c.authenticate = func() (ssh.AuthMethod, io.Closer, error) {
			m, e := fileAuthentication(keyPath, keyName)

			return m, nil, e
		}
	}
}
