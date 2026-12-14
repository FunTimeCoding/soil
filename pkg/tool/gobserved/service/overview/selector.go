package overview

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strconv"
	"strings"
)

func selector(pairs ...[2]string) string {
	var parts []string

	for _, p := range pairs {
		parts = append(parts, join.Empty(p[0], "=", strconv.Quote(p[1])))
	}

	return join.Empty("{", strings.Join(parts, ", "), "}")
}
