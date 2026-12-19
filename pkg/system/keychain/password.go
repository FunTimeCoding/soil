package keychain

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"strings"
)

func Password(x context.Context, service string) string {
	return strings.TrimSpace(
		run.New().Start(
			x,
			constant.KeychainCommand,
			constant.KeychainFind,
			"-s",
			service,
			"-w",
		),
	)
}
