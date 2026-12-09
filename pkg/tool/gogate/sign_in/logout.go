package sign_in

import "os"

func (s *SignIn) Logout() (bool, error) {
	found, e := s.store.DeleteToken()

	if e != nil {
		return false, e
	}

	if f := os.RemoveAll(s.directory); f != nil {
		return found, f
	}

	return found, nil
}
