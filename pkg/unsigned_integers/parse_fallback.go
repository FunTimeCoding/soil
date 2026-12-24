package unsigned_integers

import (
	"strconv"
	"strings"
)

func ParseFallback(
	i string,
	fallback uint,
) uint {
	if result, e := strconv.ParseUint(strings.TrimSpace(i), 10, 64); e == nil {
		return uint(result)
	}

	return fallback
}
