package mock_client

func (c *Client) ChosenCertificate(mount string) string {
	n := c.mounted(mount)

	for _, i := range n.Issuer {
		if i.Identifier == n.Chosen {
			return i.Certificate
		}
	}

	return ""
}
