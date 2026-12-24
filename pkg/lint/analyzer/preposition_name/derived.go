package preposition_name

import "go/types"

func derived(s *types.Signature) bool {
	if s.Recv() != nil || s.Params().Len() == 0 || s.Results().Len() != 1 {
		return false
	}

	t := s.Results().At(0).Type()

	return types.Identical(s.Params().At(0).Type(), t) && carrier(t)
}
