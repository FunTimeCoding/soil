package shell_script

import "slices"

func (s *Script) Any(match func(*Call) bool) bool {
	return slices.ContainsFunc(s.Calls, match)
}
