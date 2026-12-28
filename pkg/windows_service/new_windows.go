//go:build windows

package windows_service

import "context"

func New(body func(context.Context)) *Handler {
	return &Handler{body: body}
}
