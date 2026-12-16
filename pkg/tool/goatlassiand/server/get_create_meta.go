package server

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/convert"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/server"
	"github.com/funtimecoding/soil/pkg/web/error_response"
	"strings"
)

func (s *Server) GetCreateMeta(
	x context.Context,
	r server.GetCreateMetaRequestObject,
) (server.GetCreateMetaResponseObject, error) {
	var expand []string

	if r.Params.Expand != nil {
		for v := range strings.SplitSeq(*r.Params.Expand, ",") {
			expand = append(expand, strings.TrimSpace(v))
		}
	}

	t, e := s.service.CreateMeta(x, r.Params.Project, r.Params.IssueType)

	if forbidden.Is(e) {
		return server.GetCreateMeta403JSONResponse(*error_response.New(e)), nil
	}

	if not_found.Is(e) {
		return server.GetCreateMeta404JSONResponse(*error_response.New(e)), nil
	}

	if unavailable.Is(e) {
		return server.GetCreateMeta503JSONResponse(*error_response.New(e)), nil
	}

	if e != nil {
		return server.GetCreateMeta500JSONResponse(*s.answer(x, e)), nil
	}

	var result server.GetCreateMeta200JSONResponse

	for _, f := range convert.JiraCreateMeta(t, expand) {
		field := &server.CreateMetaField{
			Name:     f.Name,
			Key:      f.Key,
			Required: f.Required,
			Schema:   f.Schema,
		}

		if len(f.AllowedValues) > 0 {
			var allowed []server.CreateMetaAllowed

			for _, a := range f.AllowedValues {
				allowed = append(
					allowed,
					server.CreateMetaAllowed{
						Identifier: a.Identifier,
						Value:      a.Value,
					},
				)
			}

			field.AllowedValues = &allowed
		}

		result = append(result, field)
	}

	return result, nil
}
