package provider_client

func (c *Client) GetClientSecretPlainText() ([]byte, bool, error) {
	return nil, c.Row.Secret != "", nil
}
