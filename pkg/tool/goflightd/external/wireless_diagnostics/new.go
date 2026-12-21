package wireless_diagnostics

import "context"

func New(command func(x context.Context, s ...string) (string, error)) *Diagnostics {
	return &Diagnostics{command: command}
}
