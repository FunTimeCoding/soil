//go:build unix

package windows_service

import "context"

func Run(func(context.Context)) bool {
	return false
}
