package remediation_concern

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_selection"
)

func (s *Service) openItems(
	x context.Context,
) ([]*remediation_item.Item, error) {
	r, e := s.remediation.List(
		x,
		system_selection.New().WithMinimum(constant.CriticalScore),
	)

	if e != nil {
		return nil, e
	}

	var result []*remediation_item.Item

	for _, i := range r.Items {
		if _, okay := constant.ConcernKinds[i.Kind]; okay && !i.Addressed {
			result = append(result, i)
		}
	}

	return result, nil
}
