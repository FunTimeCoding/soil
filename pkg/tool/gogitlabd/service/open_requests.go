package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
)

func (s *Service) openRequests(
	x context.Context,
	instance string,
) ([]*request_entry.Entry, error) {
	projects, e := s.Projects(x, instance, "")

	if e != nil {
		return nil, e
	}

	var result []*request_entry.Entry

	for _, p := range projects {
		requests, f := guarded(
			x,
			s,
			instance,
			func(
				y context.Context,
				c face.GitLabClient,
			) ([]*merge_request.Request, error) {
				return c.ProjectMergeRequests(y, p.Identifier, "")
			},
		)

		if f != nil {
			return nil, f
		}

		for _, r := range requests {
			result = append(result, request_entry.New(instance, r))
		}
	}

	return result, nil
}
