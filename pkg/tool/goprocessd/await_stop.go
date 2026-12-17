package goprocessd

import "context"

func AwaitStop(
	x context.Context,
	done <-chan struct{},
) {
	select {
	case <-done:
	case <-x.Done():
	}
}
