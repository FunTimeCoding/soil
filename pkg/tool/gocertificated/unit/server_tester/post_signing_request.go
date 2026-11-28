package server_tester

import (
	"bytes"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/server"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
)

func (o *Tester) PostSigningRequest(
	c *client.ClientWithResponses,
	b *server.SigningRequestBody,
) *client.PostSigningRequestResponse {
	o.t.Helper()
	result, e := c.PostSigningRequestWithBodyWithResponse(
		o.t.Context(),
		webConstant.Object,
		bytes.NewReader(notation.Marshal(b)),
	)
	assert.FatalOnError(o.t, e)

	return result
}
