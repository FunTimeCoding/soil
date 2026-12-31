package gocertificate

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
)

func readListing(
	x context.Context,
	c face.Client,
) (*Listing, error) {
	authorities, e := c.ListAuthorities(x)

	if e != nil {
		return nil, e
	}

	requests, f := c.ListAuthorityRequests(x)

	if f != nil {
		return nil, f
	}

	result := newListing()

	for _, a := range authorities {
		result.Authorities = append(result.Authorities, newAuthoritySummary(&a))
	}

	for _, q := range requests {
		result.Requests = append(result.Requests, newRequestSummary(&q))
	}

	return result, nil
}
