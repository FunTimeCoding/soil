package block

import (
	"github.com/funtimecoding/soil/pkg/text/constant"
	"slices"
	"strconv"
)

func opening(line string) (string, int, bool) {
	if slices.Contains(constant.Openings, line) {
		return line, 0, true
	}

	m := constant.CountedSearch.FindStringSubmatch(line)

	if m == nil {
		return "", 0, false
	}

	count, e := strconv.Atoi(m[1])

	if e != nil {
		return "", 0, false
	}

	return constant.SearchMarker, count, true
}
