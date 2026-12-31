package remediation_concern

import (
	"context"
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
)

func (s *Service) putConcerns(
	x context.Context,
	stale map[string]bool,
) error {
	items, e := s.openItems(x)

	if e != nil {
		return e
	}

	kinds := map[string][]*remediation_item.Item{}

	for _, i := range items {
		kind := constant.ConcernKinds[i.Kind]
		kinds[kind] = append(kinds[kind], i)
	}

	for _, kind := range s.concernTracker.Kinds() {
		concerns, f := s.kindConcerns(x, kind, kinds[kind], stale)

		if f != nil {
			return f
		}

		s.concernTracker.Put(kind, serviceConcernConstant.EmptySource, concerns)
	}

	return nil
}
