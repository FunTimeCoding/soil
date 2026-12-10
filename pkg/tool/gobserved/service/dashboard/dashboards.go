package dashboard

import (
	"cmp"
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/listing"
	"slices"
)

func (s *Service) Dashboards(x context.Context) ([]*listing.Listing, error) {
	live, e := peer.Guarded(x, s.guard, s.client.Dashboards)

	if e != nil {
		return nil, e
	}

	account, f := peer.Guarded(x, s.guard, s.client.AccountName)

	if f != nil {
		return nil, f
	}

	var result []*listing.Listing
	seen := map[string]bool{}

	for _, d := range live {
		l, g := s.liveListing(x, d.Identifier, account)

		if g != nil {
			return nil, g
		}

		seen[d.Identifier] = true
		result = append(result, l)
	}

	for _, d := range s.dashboards {
		if !seen[d.Identifier] {
			l := listing.New(d.Identifier, d.Title)
			l.InGit = true
			result = append(result, l)
		}
	}

	slices.SortFunc(
		result,
		func(a *listing.Listing, b *listing.Listing) int {
			return cmp.Compare(a.Identifier, b.Identifier)
		},
	)

	return result, nil
}
