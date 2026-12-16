package gosource

import "github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"

func diffParameters(
	module string,
	source string,
	target string,
	text bool,
) *client.GetDiffParams {
	result := &client.GetDiffParams{Module: module}

	if source != "" {
		result.Source = &source
	}

	if target != "" {
		result.Target = &target
	}

	if text {
		result.Text = &text
	}

	return result
}
