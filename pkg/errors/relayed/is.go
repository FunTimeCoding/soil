package relayed

import "errors"

func Is(e error) bool {
	var target *RelayedError

	return errors.As(e, &target)
}
