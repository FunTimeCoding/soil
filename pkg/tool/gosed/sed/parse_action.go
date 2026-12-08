package sed

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"strings"
)

func ParseAction(raw string) (*Action, error) {
	before, after, okay := strings.Cut(raw, ":")

	if !okay {
		return nil, fmt.Errorf("action missing colon separator: %s", raw)
	}

	path := before
	remainder := after
	prefix, value := key_value.Equals(remainder)

	return &Action{Path: path, Prefix: prefix, Value: value}, nil
}
