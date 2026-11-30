package whitelist

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"strings"
)

func domain(raw string) (string, error) {
	result := strings.TrimPrefix(
		strings.ToLower(strings.TrimSpace(raw)),
		stringsConstant.Dot,
	)

	if !constant.BareDomain.MatchString(result) {
		return "", validation.New("not a bare domain: %q", raw)
	}

	return result, nil
}
