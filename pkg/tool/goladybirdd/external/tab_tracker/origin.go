package tab_tracker

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/url"
	"strings"
)

func Origin(locator string) (string, string) {
	l, e := url.Parse(locator)

	if e != nil || l.Host == "" ||
		(l.Scheme != webConstant.Insecure && l.Scheme != webConstant.Secure) {
		return "", ""
	}

	return join.Empty(l.Scheme, "://", l.Host), strings.ToLower(l.Hostname())
}
