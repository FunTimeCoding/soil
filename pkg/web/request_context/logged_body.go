package request_context

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"net/url"
)

func (c *Context) loggedBody() string {
	b := c.Body()

	if len(c.credential.Fields) == 0 {
		return b
	}

	v, e := url.ParseQuery(b)

	if e != nil {
		return constant.TelemetryRedacted
	}

	for _, f := range c.credential.Fields {
		if v.Has(f) {
			v.Set(f, constant.TelemetryRedacted)
		}
	}

	return v.Encode()
}
