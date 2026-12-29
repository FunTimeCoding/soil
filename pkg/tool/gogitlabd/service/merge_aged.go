package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"time"
)

func (s *Service) mergeAged(
	x context.Context,
	r *request_entry.Entry,
) (bool, error) {
	project := r.Request.Project
	identifier := r.Request.Identifier
	v, e := s.MergeRequest(x, r.Instance, project, identifier)

	if e != nil {
		return false, e
	}

	if !s.mergeReady(v.Raw) {
		return false, nil
	}

	c, f := s.ReadCommit(x, r.Instance, project, v.Raw.SHA)

	if f != nil {
		return false, f
	}

	if c.Date == nil || time.Since(*c.Date) < s.mergeAge {
		return false, nil
	}

	_, g := s.MergeMergeRequest(x, r.Instance, project, identifier, v.Raw.SHA)

	if conflict.Is(g) {
		s.mergeLogger.Structured(
			constant.DelayedMergeRefused,
			constant.LogRequest,
			r.Reference(),
			constant.LogError,
			g.Error(),
		)

		return false, nil
	}

	if g != nil {
		return false, g
	}

	s.mergeLogger.Structured(
		constant.DelayedMergeDone,
		constant.LogRequest,
		r.Reference(),
		constant.LogTitle,
		v.Title,
	)

	return true, nil
}
