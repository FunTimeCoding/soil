package cleaner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"slices"
)

func (s *Service) targets(
	x context.Context,
	due []string,
	profile map[string][]string,
) (map[string][]string, error) {
	origins := map[string]string{}

	for _, v := range due {
		_, host := tab_tracker.Origin(v)
		origins[host] = v
	}

	for domain := range profile {
		if _, found := origins[domain]; !found {
			origins[domain] = join.Empty(webConstant.Secure, "://", domain)
		}
	}

	result := map[string][]string{}

	for host, origin := range origins {
		if s.tabs.Open(host) {
			continue
		}

		kept, e := s.whitelist.Kept(x, host)

		if e != nil {
			return nil, e
		}

		if kept {
			continue
		}

		paths := append([]string{"/"}, profile[host]...)
		slices.Sort(paths)
		result[origin] = slices.Compact(paths)
	}

	return result, nil
}
