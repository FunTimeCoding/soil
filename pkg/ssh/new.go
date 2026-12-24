package ssh

import "github.com/funtimecoding/soil/pkg/ssh/constant"

func New(
	user string,
	host string,
	secure bool,
	o ...Option,
) *Client {
	result := &Client{
		user:         user,
		host:         host,
		port:         constant.Port,
		secure:       secure,
		authenticate: agentAuthentication,
		Panic:        true,
	}

	for _, p := range o {
		p(result)
	}

	return result
}
