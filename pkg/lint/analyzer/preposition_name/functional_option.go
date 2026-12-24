package preposition_name

import "go/types"

func functionalOption(s *types.Signature) bool {
	if s.Recv() != nil || s.Results().Len() != 1 {
		return false
	}

	_, function := s.Results().At(0).Type().Underlying().(*types.Signature)

	return function
}
