package model_context_configuration

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"os"
	"strings"
)

func Expand(
	s string,
	lookup func(string) (string, bool),
) string {
	return os.Expand(
		s,
		func(name string) string {
			name, fallback, _ := strings.Cut(name, constant.ExpansionDefault)

			if v, okay := lookup(name); okay {
				return v
			}

			return fallback
		},
	)
}
