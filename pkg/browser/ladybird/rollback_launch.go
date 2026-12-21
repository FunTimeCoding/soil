package ladybird

func (c *Client) rollbackLaunch() {
	if v := recover(); v != nil {
		c.stopDriver()
		panic(v)
	}
}
