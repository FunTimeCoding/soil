package unguarded_peer

import "go/types"

func takesGuard(s *types.Signature) bool {
	for v := range s.Params().Variables() {
		if isGuard(v.Type()) {
			return true
		}
	}

	return false
}
