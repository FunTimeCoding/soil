package service

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"net/url"
	"strings"
)

func locatorHost(locator string) string {
	if !strings.Contains(locator, "://") {
		locator = join.Empty("//", locator)
	}

	l, e := url.Parse(locator)

	if e != nil {
		return ""
	}

	return strings.ToLower(l.Hostname())
}
