package wireless_diagnostics

import "context"

type Diagnostics struct {
	command func(x context.Context, s ...string) (string, error)
}
