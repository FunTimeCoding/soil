package request_context

func (c *Context) WithCredential(v Credential) *Context {
	c.credential = v

	return c
}
