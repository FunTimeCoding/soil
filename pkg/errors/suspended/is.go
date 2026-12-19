package suspended

import "errors"

func Is(e error) bool {
	var target *Suspended

	return errors.As(e, &target)
}
