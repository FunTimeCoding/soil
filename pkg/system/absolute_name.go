package system

import "context"

func AbsoluteName(x context.Context) string {
	return Run(x, "hostname", "-f")
}
