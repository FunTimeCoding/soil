package client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/client/refusing"
	"github.com/prometheus/client_golang/api"
	"net/http"
)

func New(
	locator string,
	r http.RoundTripper,
) *refusing.Client {
	result, e := api.NewClient(api.Config{Address: locator, RoundTripper: r})
	errors.PanicOnError(e)

	return refusing.New(result)
}
