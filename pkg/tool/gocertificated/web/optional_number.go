package web

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"strconv"
	"strings"
)

func optionalNumber(
	target **int,
	value string,
) error {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return nil
	}

	result, e := strconv.Atoi(trimmed)

	if e != nil {
		return validation.New(constant.ValidDayNotNumber, value)
	}

	*target = &result

	return nil
}
