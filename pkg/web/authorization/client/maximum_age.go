package client

import (
	"github.com/funtimecoding/soil/pkg/web/constant"
	"strconv"
)

func maximumAge(s string) int {
	result, e := strconv.Atoi(s)

	if e != nil ||
		result <= 0 ||
		result > int(constant.AuthorizationSessionCeiling.Seconds()) {
		return 0
	}

	return result
}
