package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gojellyfind/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"strings"
)

func (s *Server) SearchItems(
	x context.Context,
	r server.SearchItemsRequestObject,
) (server.SearchItemsResponseObject, error) {
	var types []string

	if r.Params.Types != nil {
		for t := range strings.SplitSeq(*r.Params.Types, ",") {
			types = append(types, strings.TrimSpace(t))
		}
	}

	page := 0
	pageSize := 0

	if r.Params.Page != nil {
		page = *r.Params.Page
	}

	if r.Params.PageSize != nil {
		pageSize = *r.Params.PageSize
	}

	result, e := s.service.SearchItems(x, r.Params.Q, types, page, pageSize)

	if unavailable.Is(e) {
		return server.SearchItems503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.SearchItems500JSONResponse(*s.answer(x, e)), nil
	}

	rows := make([]server.Item, 0, len(result.Items))

	for _, v := range result.Items {
		rows = append(rows, *convertItem(v))
	}

	return server.SearchItems200JSONResponse(
		server.SearchResult{
			Total: result.Total,
			Page:  result.Page,
			Items: rows,
		},
	), nil
}
