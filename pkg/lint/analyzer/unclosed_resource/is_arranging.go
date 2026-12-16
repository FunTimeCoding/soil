package unclosed_resource

import "go/types"

func (s *Summaries) isArranging(f *types.Func) bool {
	if s == nil || f == nil {
		return false
	}

	return s.arranges[functionKey(f)]
}
