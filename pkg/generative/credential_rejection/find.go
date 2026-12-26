package credential_rejection

import "errors"

func Find(e error) *Rejection {
	r, _ := errors.AsType[*Rejection](e)

	return r
}
