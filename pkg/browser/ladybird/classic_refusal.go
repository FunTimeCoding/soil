package ladybird

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
	"github.com/funtimecoding/soil/pkg/notation"
)

func classicRefusal(
	_ int,
	body []byte,
) error {
	v := response.NewClassic()

	if notation.DecodeBytes(body, v) != nil || v.Value.Error == "" {
		return nil
	}

	return refusal(v.Value.Error, v.Value.Message)
}
