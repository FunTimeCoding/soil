package jinja_parser

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"strings"
)

func numeric(text string) string {
	return strings.ReplaceAll(text, string(constant.Underscore), "")
}
