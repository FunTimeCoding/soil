package integers

import (
	"strconv"
	"strings"
)

func Parse(s string) (int, error) {
	result, e := strconv.ParseInt(strings.TrimSpace(s), 10, 32)

	if e != nil {
		return 0, e
	}

	return int(result), nil
}
