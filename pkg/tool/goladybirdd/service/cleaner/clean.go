package cleaner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"maps"
	"slices"
)

func (s *Service) clean(
	x context.Context,
	targets map[string][]string,
) []error {
	w := context.WithoutCancel(x)
	tab, e := peer.Guarded(
		w,
		s.guard,
		func(y context.Context) (string, error) {
			return s.client.CreateTab(y, true)
		},
	)

	if e != nil {
		return []error{e}
	}

	s.tabs.MarkCleaner(tab)
	var result []error
	intercept, f := peer.Guarded(
		w,
		s.guard,
		func(y context.Context) (string, error) {
			return s.client.AddIntercept(y, tab)
		},
	)

	if f != nil {
		result = append(result, f)
	} else {
		for _, origin := range slices.Sorted(maps.Keys(targets)) {
			for _, path := range targets[origin] {
				if g := s.guard.Attempt(
					w,
					func(y context.Context) error {
						return s.client.Navigate(
							y,
							tab,
							join.Empty(origin, path),
						)
					},
				); g != nil {
					result = append(result, g)

					continue
				}

				if g := s.guard.Attempt(
					w,
					func(y context.Context) error {
						return s.client.DeleteCookies(y, tab)
					},
				); g != nil {
					result = append(result, g)
				}
			}
		}

		if g := s.guard.Attempt(
			w,
			func(y context.Context) error {
				return s.client.RemoveIntercept(y, intercept)
			},
		); g != nil {
			result = append(result, g)
		}
	}

	if g := s.guard.Attempt(
		w,
		func(y context.Context) error { return s.client.CloseTab(y, tab) },
	); g != nil {
		result = append(result, g)
	}

	return result
}
