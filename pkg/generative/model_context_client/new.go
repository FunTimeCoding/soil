package model_context_client

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"net/http"
	"testing"
)

func New(
	t *testing.T,
	endpoint string,
	base http.RoundTripper,
) *Client {
	t.Helper()
	s, e := Session(t.Context(), endpoint, base)
	assert.FatalOnError(t, e)
	result := &Client{t: t, session: s}
	t.Cleanup(result.Close)

	return result
}
