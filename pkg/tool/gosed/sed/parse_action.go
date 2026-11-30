package sed

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/split/key_value"
	"strings"
)

func ParseAction(raw string) (*Action, error) {
	colon := strings.IndexByte(raw, ':')

	if colon < 0 {
		return nil, fmt.Errorf("action missing colon separator: %s", raw)
	}

	path := raw[:colon]
	remainder := raw[colon+1:]
	prefix, value := key_value.Equals(remainder)

	return &Action{Path: path, Prefix: prefix, Value: value}, nil
}
