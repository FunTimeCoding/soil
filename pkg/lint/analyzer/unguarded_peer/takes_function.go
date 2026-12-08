package unguarded_peer

import "go/types"

func takesFunction(s *types.Signature) bool {
	for v := range s.Params().Variables() {
		_, okay := v.Type().Underlying().(*types.Signature)

		if okay {
			return true
		}
	}

	return false
}
