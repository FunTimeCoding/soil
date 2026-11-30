package ssh

import (
	"fmt"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func (c *Client) hostKeyCallback() (ssh.HostKeyCallback, error) {
	if !c.secure {
		return ssh.InsecureIgnoreHostKey(), nil
	}

	if c.knownHosts == "" {
		return nil, fmt.Errorf("secure dial without a known hosts path")
	}

	result, e := knownhosts.New(c.knownHosts)

	if e != nil {
		return nil, fmt.Errorf("read known hosts: %w", e)
	}

	return result, nil
}
