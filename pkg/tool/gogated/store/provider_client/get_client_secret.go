package provider_client

import "authelia.com/provider/oauth2"

func (c *Client) GetClientSecret() oauth2.ClientSecret {
	return oauth2.NewBCryptClientSecret(c.Row.Secret)
}
