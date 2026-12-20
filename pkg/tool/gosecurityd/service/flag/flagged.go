package flag

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

func (s *Service) Flagged(
	name remediation_subject.Subject,
) (*flag.Flag, error) {
	if e := name.Check(); e != nil {
		return nil, e
	}

	return s.store.Flag(string(name))
}
