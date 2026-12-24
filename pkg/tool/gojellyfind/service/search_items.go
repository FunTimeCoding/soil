package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/item"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/types/search"
)

func (s *Service) SearchItems(
	x context.Context,
	term string,
	types []string,
	page int,
	pageSize int,
) (*search.Result, error) {
	p := max(page, 1)
	var items []*item.Item
	var total int
	e := s.guard.Attempt(
		x,
		func(y context.Context) error {
			var f error
			items, total, f = s.client.SearchItems(y, term, types, p, pageSize)

			return f
		},
	)

	if e != nil {
		return nil, e
	}

	return search.New(items, total, p), nil
}
