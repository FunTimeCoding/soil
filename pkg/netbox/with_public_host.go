package netbox

import webConstant "github.com/funtimecoding/soil/pkg/web/constant"

func WithPublicHost(host string) Option {
	return func(c *Client) {
		c.client.GetConfig().AddDefaultHeader(
			webConstant.ForwardedHostHeader,
			host,
		)
		c.client.GetConfig().AddDefaultHeader(
			webConstant.ForwardedProtocolHeader,
			webConstant.Secure,
		)
	}
}
