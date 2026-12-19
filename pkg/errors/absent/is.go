package absent

import "errors"

func Is(e error) bool {
	var target *Absent

	return errors.As(e, &target)
}
