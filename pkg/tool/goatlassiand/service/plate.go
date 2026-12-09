package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/types/plate"
)

func (s *Service) Plate(x context.Context) (*plate.Plate, error) {
	closed, e := s.closedStatus(x)

	if e != nil {
		return nil, e
	}

	result := plate.New()
	var f error

	if result.Issues, f = s.searchClosed(
		x,
		constant.PlateQuery,
		closed,
	); f != nil {
		return nil, f
	}

	if result.WatchedIssues, f = s.searchClosed(
		x,
		constant.WatchedIssuesQuery,
		closed,
	); f != nil {
		return nil, f
	}

	if result.Newest, f = s.newest(x, closed); f != nil {
		return nil, f
	}

	if result.Favorites, f = peer.Guarded(
		x,
		s.confluenceGuard,
		s.confluence.Favorites,
	); f != nil {
		return nil, f
	}

	if result.Watched, f = peer.Guarded(
		x,
		s.confluenceGuard,
		s.confluence.Watched,
	); f != nil {
		return nil, f
	}

	return result, nil
}
