package preposition_name

import "go/types"

func builder(s *types.Signature) bool {
	r := s.Results()

	if s.Recv() == nil || r.Len() == 0 || r.Len() > 2 {
		return false
	}

	if r.Len() == 2 && !isError(r.At(1).Type()) {
		return false
	}

	return types.Identical(s.Recv().Type(), r.At(0).Type())
}
