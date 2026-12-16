package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/golinkaced/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
)

func (s *Server) GetLinks(
	x context.Context,
	r server.GetLinksRequestObject,
) (server.GetLinksResponseObject, error) {
	page := 1

	if r.Params.Page != nil {
		page = int(*r.Params.Page)
	}

	if r.Params.List != nil {
		links, e := s.service.ListLinks(x, int(*r.Params.List))

		if forbidden.Is(e) {
			return server.GetLinks403JSONResponse(*error_response.New(e)), nil
		}

		if unavailable.Is(e) {
			return server.GetLinks503JSONResponse(*error_response.New(e)), nil
		}

		if e != nil {
			return server.GetLinks500JSONResponse(*s.answer(x, e)), nil
		}

		result := make([]server.Link, len(links))

		for i, l := range links {
			result[i] = server.Link{
				Identifier: int32(l.Identifier),
				Name:       l.Title,
				Link:       l.Link,
			}
		}

		total := len(result)

		return server.GetLinks200JSONResponse(
			server.LinkPage{Total: &total, Links: &result},
		), nil
	}

	v, e := s.service.LinksPage(x, page)

	if forbidden.Is(e) {
		return server.GetLinks403JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetLinks503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetLinks500JSONResponse(*s.answer(x, e)), nil
	}

	result := make([]server.Link, len(v.Items))

	for i, l := range v.Items {
		result[i] = server.Link{
			Identifier: int32(l.Identifier),
			Name:       l.Title,
			Link:       l.Link,
		}
	}

	total := v.Total

	return server.GetLinks200JSONResponse(
		server.LinkPage{Total: &total, Links: &result},
	), nil
}
