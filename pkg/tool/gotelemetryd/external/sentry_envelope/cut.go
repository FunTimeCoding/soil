package sentry_envelope

import (
	"bytes"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func cut(b []byte) (*item, []byte, []byte, error) {
	header, rest, _ := bytes.Cut(b, []byte("\n"))
	result := &item{}

	if e := json.Unmarshal(header, result); e != nil {
		return nil, nil, nil, validation.New(
			"item header not decoded: %s",
			e.Error(),
		)
	}

	if result.Length == nil {
		payload, remaining, _ := bytes.Cut(rest, []byte("\n"))

		return result, payload, remaining, nil
	}

	length := *result.Length

	if length < 0 || length > len(rest) {
		return nil, nil, nil, validation.New(
			"item length %d does not fit its %d bytes",
			length,
			len(rest),
		)
	}

	return result, rest[:length], bytes.TrimPrefix(
		rest[length:],
		[]byte("\n"),
	), nil
}
