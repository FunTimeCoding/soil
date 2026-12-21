package command_tester

import "context"

func Answer(output string) func(x context.Context, s ...string) (string, error) {
	return func(context.Context, ...string) (string, error) {
		return output, nil
	}
}
