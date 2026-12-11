package unclosed_resource

import "go/types"

func (s *Summaries) obligates(t types.Type) bool {
	if !carriesObligation(t) {
		return false
	}

	if s == nil {
		return true
	}

	named, okay := dereference(t).(*types.Named)

	if !okay || named.Obj().Pkg() == nil {
		return true
	}

	return !s.inert[typeKey(named.Origin().Obj())]
}
