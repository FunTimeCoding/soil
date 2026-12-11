package unclosed_resource

import "go/types"

func ownCloseReleases(
	s *Summaries,
	holder *types.Named,
	field *types.Var,
) bool {
	return len(closeIndex(holder)) == 1 &&
		s.releasesField(typeKey(holder.Origin().Obj()), field.Name())
}
