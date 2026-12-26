package probe

import "context"

func Ask(x context.Context) error {
	return x.Err()
}
