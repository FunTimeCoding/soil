package goclaude

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/errors"
)

func parseStatusLineInput(body []byte) *StatusLineInput {
	var input StatusLineInput
	errors.Panic(json.Unmarshal(body, &input))

	return &input
}
