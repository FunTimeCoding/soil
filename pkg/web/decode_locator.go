package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"net/url"
)

func DecodeLocator(s string) string {
	result, e := url.QueryUnescape(s)
	errors.Panic(e)

	return result
}
