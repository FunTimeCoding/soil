package cleaner

import "context"

func (s *Service) Sweep(context.Context) []error {
	if e := s.closeAbsent(); e != nil {
		return []error{e}
	}

	due := s.tabs.Due()

	if len(due) == 0 {
		return nil
	}

	profile, e := s.whitelist.ProfileCookies()

	if e != nil {
		return []error{e}
	}

	targets, f := s.targets(due, profile)

	if f != nil {
		return []error{f}
	}

	if len(targets) == 0 {
		return nil
	}

	return s.clean(targets)
}
