package target_match

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"slices"
	"strings"
)

func listMatch(
	target string,
	identifier string,
) bool {
	return slices.Contains(
		strings.Split(target, constant.ListSeparator),
		identifier,
	)
}
