//go:build windows

package windows_service

import "context"

type Handler struct {
	body func(context.Context)
}
