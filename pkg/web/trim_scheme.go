package web

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strings"
)

func TrimScheme(s string) string {
	if after, okay := strings.CutPrefix(s, constant.SecurePrefix); okay {
		return after
	}

	if after, okay := strings.CutPrefix(s, constant.InsecurePrefix); okay {
		return after
	}

	return s
}
