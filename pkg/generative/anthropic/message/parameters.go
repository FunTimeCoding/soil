package message

import "github.com/anthropics/anthropic-sdk-go/v2"

func Parameters(v []*Message) []anthropic.MessageParam {
	result := make([]anthropic.MessageParam, len(v))

	for i, m := range v {
		result[i] = m.Parameter()
	}

	return result
}
