package model_context

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model_context/argument"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_filter"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

func (s *Server) listCertificates(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListCertificates,
) (*mcp.CallToolResult, error) {
	f := certificate_filter.New()

	if a.Authority != "" {
		f.Authority(a.Authority)
	}

	if a.Kind != "" {
		f.Kind(a.Kind)
	}

	if a.Limit != 0 {
		f.Limit(int(a.Limit))
	}

	if a.Revoked != nil {
		f.Revoked(*a.Revoked)
	}

	if a.ExpiryCutoff != "" {
		before, e := time.Parse(time.RFC3339, a.ExpiryCutoff)

		if e != nil {
			return response.Fail("expiry_cutoff is not a timestamp: %v", e)
		}

		f.ExpiryCutoff(before)
	}

	result, e := s.service.Certificates(x, f)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(convert.Certificates(result))
}
