package cleaner

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"maps"
	"slices"
)

func (s *Service) clean(targets map[string][]string) []error {
	tab, e := guarded(
		s,
		func() (string, error) { return s.client.CreateTab(true) },
	)

	if e != nil {
		return []error{e}
	}

	s.tabs.MarkCleaner(tab)
	var result []error
	intercept, f := guarded(
		s,
		func() (string, error) { return s.client.AddIntercept(tab) },
	)

	if f != nil {
		result = append(result, f)
	} else {
		for _, origin := range slices.Sorted(maps.Keys(targets)) {
			for _, path := range targets[origin] {
				if g := s.attempt(
					func() error {
						return s.client.Navigate(tab, join.Empty(origin, path))
					},
				); g != nil {
					result = append(result, g)

					continue
				}

				if g := s.attempt(
					func() error { return s.client.DeleteCookies(tab) },
				); g != nil {
					result = append(result, g)
				}
			}
		}

		if g := s.attempt(
			func() error { return s.client.RemoveIntercept(intercept) },
		); g != nil {
			result = append(result, g)
		}
	}

	if g := s.attempt(func() error { return s.client.CloseTab(tab) }); g != nil {
		result = append(result, g)
	}

	return result
}
