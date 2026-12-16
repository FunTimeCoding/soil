package model_context

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/generative/mark/response"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/argument"
	discordResponse "github.com/funtimecoding/soil/pkg/tool/godiscordd/model_context/response"
	"github.com/mark3labs/mcp-go/mcp"
	"time"
)

func (s *Server) GetChannelHistory(
	x context.Context,
	_ mcp.CallToolRequest,
	a argument.GetChannelHistory,
) (*mcp.CallToolResult, error) {
	channel, e := parseIdentifier("channel_id", a.ChannelIdentifier)

	if e != nil {
		return response.Fail("%v", e)
	}

	var since time.Time

	if a.MaximumAge != "" {
		parsed, f := parseMoment(a.MaximumAge)

		if f != nil {
			return response.Fail("invalid since format: %v", f)
		}

		since = parsed
	}

	limit := a.Limit

	if limit <= 0 {
		limit = constant.HistoryLimit
	}

	messages, truncated, g := s.service.History(x, channel, since, limit)

	if g != nil {
		return s.answer(x, g)
	}

	result := map[string]any{
		"messages": discordResponse.NewMessageSlice(messages),
		"limit":    limit,
	}

	if truncated > 0 {
		result["note"] = fmt.Sprintf(
			"showing the newest %d of %d messages since %s - narrow since or raise limit for more",
			limit,
			limit+truncated,
			a.MaximumAge,
		)
	}

	return response.SuccessAny(result)
}
