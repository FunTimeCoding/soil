package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) ChooseAuthorityCertificate(
	x context.Context,
	b client.ChooseAuthorityCertificateJSONRequestBody,
) error {
	r, e := c.client.ChooseAuthorityCertificateWithResponse(x, b)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusNoContent {
		return refusal.New(
			"choose authority certificate",
			r.HTTPResponse,
			r.Body,
		)
	}

	return nil
}
