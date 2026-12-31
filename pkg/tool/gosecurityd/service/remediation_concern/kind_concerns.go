package remediation_concern

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	serviceConcernConstant "github.com/funtimecoding/soil/pkg/service_concern/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
	"slices"
)

func (s *Service) kindConcerns(
	x context.Context,
	kind string,
	items []*remediation_item.Item,
	stale map[string]bool,
) ([]*concern.Concern, error) {
	subjects := make([]string, 0, len(items))

	for _, i := range items {
		subjects = append(subjects, string(i.Subject))
	}

	times, e := s.startTimeStore.Put(
		x,
		kind,
		serviceConcernConstant.EmptySource,
		subjects,
		s.clock(),
	)

	if e != nil {
		return nil, e
	}

	var result []*concern.Concern

	for _, i := range items {
		if text := reason(i, stale); text != "" {
			result = append(
				result,
				concern.New(
					kind,
					string(i.Subject),
					text,
					times[string(i.Subject)],
					s.page,
				),
			)
		}
	}

	slices.SortFunc(
		result,
		func(a *concern.Concern, b *concern.Concern) int {
			return cmp.Compare(a.Subject, b.Subject)
		},
	)

	return result, nil
}
