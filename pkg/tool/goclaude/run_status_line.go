package goclaude

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/face"
)

func RunStatusLine(
	x context.Context,
	c face.Client,
	body []byte,
) string {
	input := parseStatusLineInput(body)
	reportContext(x, c, input)
	context := fmt.Sprintf("%d%%", int(input.ContextWindow.UsedPercentage))
	model := input.Model.DisplayName

	if model == "" {
		return context
	}

	return join.Space(model, context)
}
