package sign_in

import (
	"context"
	"os"
)

func (s *SignIn) Logout(x context.Context) (bool, error) {
	found, e := s.store.DeleteToken(x)

	if e != nil {
		return false, e
	}

	if f := os.RemoveAll(s.directory); f != nil {
		return found, f
	}

	return found, nil
}
