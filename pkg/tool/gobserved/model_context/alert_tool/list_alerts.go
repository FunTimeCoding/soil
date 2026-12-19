package alert_tool

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/alert_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/model_context/alert_tool/argument"
	"github.com/mark3labs/mcp-go/mcp"
	"strings"
)

func (s *Server) listAlerts(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.ListAlerts,
) (*mcp.CallToolResult, error) {
	instance, e := s.instances.Resolve(x)

	if e != nil {
		return s.answer(x, e)
	}

	f := alert_filter.New()
	f.Receiver = a.Receiver

	if a.Filter != "" {
		f.Filter = strings.Split(a.Filter, ",")
	}

	if a.Active != "" {
		v := a.Active == "true"
		f.Active = &v
	}

	if a.Silenced != "" {
		v := a.Silenced == "true"
		f.Silenced = &v
	}

	if a.Inhibited != "" {
		v := a.Inhibited == "true"
		f.Inhibited = &v
	}

	if a.Unprocessed != "" {
		v := a.Unprocessed == "true"
		f.Unprocessed = &v
	}

	v, stat, e := s.service.Alerts(x, instance, f)

	if e != nil {
		return s.answer(x, e)
	}

	return response.SuccessAny(
		alert_convert.AlertResult(v, stat, int(a.Limit), int(a.Offset)),
	)
}
