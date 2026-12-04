package target_tester

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (s *Tester) Unknown(
	kind string,
	target string,
) []string {
	s.t.Helper()

	return s.answered(kind, target, constant.TruthUnknown)
}
