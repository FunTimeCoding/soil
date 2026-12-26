package probe

import "context"

func Ask(x context.Context) error {
	return x.Err()
}

func Root() error {
	return Ask(context.Background())
}
