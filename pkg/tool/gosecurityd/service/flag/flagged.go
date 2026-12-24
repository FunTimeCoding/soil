package flag

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

func (s *Service) Flagged(
	x context.Context,
	name remediation_subject.Subject,
) (*flag.Flag, error) {
	if e := name.Check(); e != nil {
		return nil, e
	}

	return s.store.Flag(x, string(name))
}
