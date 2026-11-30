package ladybird

func (c *Client) stopOnPanic() {
	if v := recover(); v != nil {
		c.stopDriver()
		panic(v)
	}
}
