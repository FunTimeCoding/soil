package remediation_concern

import (
	"cmp"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
	"slices"
	"time"
)

func (s *Service) itemConcerns(
	items []*remediation_item.Item,
	times map[string]time.Time,
	stale map[string]bool,
) []*concern.Concern {
	var result []*concern.Concern

	for _, i := range items {
		if text := reason(i, stale); text != "" {
			result = append(
				result,
				concern.New(
					constant.ConcernKinds[i.Kind],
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
			return cmp.Or(
				a.StartTime.Compare(b.StartTime),
				cmp.Compare(a.Subject, b.Subject),
			)
		},
	)

	return result
}
