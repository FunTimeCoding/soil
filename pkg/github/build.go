package github

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/google/go-github/v93/github"
)

func build(
	token string,
	options ...github.ClientOptionsFunc,
) *Client {
	result := &Client{pool: stall_client.New().Build()}
	c, e := github.NewClient(
		append(
			[]github.ClientOptionsFunc{
				github.WithTransport(result.pool.ExchangeClient().Transport),
				github.WithAuthToken(token),
			},
			options...,
		)...,
	)
	errors.Panic(e)
	result.client = c

	return result
}
