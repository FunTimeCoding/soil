package whitelist

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/profile_domain"
	"slices"
)

func (s *Service) ProfileDomains(x context.Context) ([]*profile_domain.Domain, error) {
	entries, e := s.store.Entries(x)

	if e != nil {
		return nil, e
	}

	d, found, f := s.openProfile(x)

	if f != nil || !found {
		return nil, f
	}

	defer errors.LogClose(d)
	r, f := d.QueryContext(x, constant.CookieCountsQuery)

	if f != nil {
		return nil, f
	}

	defer errors.LogClose(r)
	var result []*profile_domain.Domain

	for r.Next() {
		var name string
		var cookies int

		if g := r.Scan(&name, &cookies); g != nil {
			return nil, g
		}

		result = append(
			result,
			profile_domain.New(
				name,
				parentDomain(name),
				cookies,
				keepingEntry(entries, name),
			),
		)
	}

	slices.SortFunc(
		result,
		func(a *profile_domain.Domain, b *profile_domain.Domain) int {
			return cmp.Or(
				cmp.Compare(a.Parent, b.Parent),
				cmp.Compare(a.Name, b.Name),
			)
		},
	)

	return result, r.Err()
}
