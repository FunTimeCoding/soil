package server_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
)

func (o *Tester) PostRoot(
	c *client.ClientWithResponses,
	certificate string,
) *client.PostRootResponse {
	o.t.Helper()
	result, e := c.PostRootWithResponse(
		o.t.Context(),
		client.PostRootJSONRequestBody{Certificate: certificate},
	)
	assert.NoError(o.t, e)

	return result
}
