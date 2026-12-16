package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/mark3labs/mcp-go/mcp"
)

func (s *Server) registerMessaging() {
	delivery := constant.DeliveryDescription

	if s.message.ChannelAlways() {
		delivery = constant.DeliveryDescriptionChannelAlways
	}

	s.server.AddTool(
		mcp.NewTool(
			constant.Send,
			mcp.WithDescription(
				"Send a message to sessions by name, or broadcast to every session seen in the last hour except your own and those labelled broadcast=off. Use for coordination: build warnings, scope handoffs, questions.",
			),
			mcp.WithArray(
				constant.Recipients,
				mcp.WithStringItems(),
				mcp.Description(
					"Recipient names - a named session is reached even when labelled broadcast=off (omit to broadcast)",
				),
			),
			mcp.WithString(
				constant.Body,
				mcp.Required(),
				mcp.Description("Message text"),
			),
			mcp.WithString(
				constant.DeliveryParameter,
				mcp.Enum(
					string(constant.DeliveryImmediate),
					string(constant.DeliveryQueued),
				),
				mcp.Description(delivery),
			),
		),
		s.send,
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.ReadMessage,
			mcp.WithDescription(
				"Read coordination messages whole by number. Use it when a delivery cut a message or held it as waiting - the delivery line names the number.",
			),
			mcp.WithArray(
				constant.Identifiers,
				mcp.Required(),
				mcp.WithNumberItems(),
				mcp.Description("Message numbers, one or several"),
			),
		),
		mcp.NewTypedToolHandler(s.readMessage),
	)
	s.server.AddTool(
		mcp.NewTool(
			constant.Pulse,
			mcp.WithDescription(
				"Send a pulse to the dashboard. Appears on the session card and detail page. Bidirectional - the dashboard can pulse back.",
			),
			mcp.WithString(
				constant.Line,
				mcp.Required(),
				mcp.Description("The line to send"),
			),
		),
		s.pulse,
	)
}
