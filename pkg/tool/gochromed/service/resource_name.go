package service

import (
	"net/url"
	"path"
	"strings"
)

func resourceName(locator string) string {
	v, e := url.Parse(locator)

	if e != nil {
		return ""
	}

	s := path.Base(strings.TrimSuffix(v.Path, "/"))

	if s == "." || s == "/" {
		return ""
	}

	return s
}
