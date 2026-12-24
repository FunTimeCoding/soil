package integers

import (
	"strconv"
	"strings"
)

func ParseFallback(
	i string,
	fallback int,
) int {
	if result, e := strconv.ParseInt(strings.TrimSpace(i), 10, 32); e == nil {
		return int(result)
	}

	return fallback
}
