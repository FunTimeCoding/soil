package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"strings"
)

func passkeyName(s string) string {
	result := strings.TrimSpace(s)

	if result == "" {
		return constant.PasskeyDefaultName
	}

	return result
}
