package system

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/finding_group"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"
	"slices"
)

func (s *Service) Groups(x context.Context, m score_minimum.Minimum) ([]*finding_group.Group, error) {
	if e := m.Check(); e != nil {
		return nil, e
	}

	details, e := s.Details(x)

	if e != nil {
		return nil, e
	}

	vulnerabilityGroups := map[string]*finding_group.Group{}

	for _, d := range details {
		for name, f := range worstEach(d.Findings) {
			if !m.Admits(f.Score) {
				continue
			}

			g, okay := vulnerabilityGroups[name]

			if !okay {
				g = finding_group.New(name, f.Score, f.Severity)
				vulnerabilityGroups[name] = g
			}

			g.Systems = append(g.Systems, d.Summary.Name)
			g.Count.Add(f.Kind())
			g.Unimportant = g.Unimportant && f.Urgency == constant.Unimportant
		}
	}

	result := make([]*finding_group.Group, 0, len(vulnerabilityGroups))

	for _, g := range vulnerabilityGroups {
		result = append(result, g)
	}

	slices.SortFunc(
		result,
		func(a *finding_group.Group, b *finding_group.Group) int {
			return cmp.Or(
				cmp.Compare(b.Score, a.Score),
				cmp.Compare(len(b.Systems), len(a.Systems)),
				cmp.Compare(a.Vulnerability, b.Vulnerability),
			)
		},
	)

	return result, nil
}
