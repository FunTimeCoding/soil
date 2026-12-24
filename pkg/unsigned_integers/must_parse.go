package unsigned_integers

import (
	"strconv"
	"strings"
)

func MustParse(i string) uint {
	result, e := strconv.ParseUint(strings.TrimSpace(i), 10, 64)

	if e != nil {
		panic(e)
	}

	return uint(result)
}
