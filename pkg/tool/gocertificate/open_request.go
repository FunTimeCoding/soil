package gocertificate

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
)

func openRequest(
	x context.Context,
	c face.Client,
	name string,
) (*client.AuthorityRequestResponse, error) {
	requests, e := c.ListAuthorityRequests(x)

	if e != nil {
		return nil, e
	}

	if len(requests) == 0 {
		return nil, validation.New(constant.RequestAbsent)
	}

	if name == "" && len(requests) == 1 {
		return &requests[0], nil
	}

	var names []string

	for _, r := range requests {
		if r.Name == name {
			return &r, nil
		}

		names = append(names, r.Name)
	}

	if name == "" {
		return nil, validation.New(
			constant.RequestAmbiguous,
			join.CommaSpace(names),
		)
	}

	return nil, validation.New(constant.RequestUnknown, name)
}
