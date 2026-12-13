package alert_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
)

func DetailPath(fingerprint string) string {
	return join.Empty(constant.AlertPath, "/", fingerprint)
}
