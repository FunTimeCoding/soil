package flag

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

func (s *Service) Mitigate(
	x context.Context,
	name remediation_subject.Subject,
	mitigation string,
) (*flag.Flag, error) {
	if e := name.Check(); e != nil {
		return nil, e
	}

	result, f := s.store.Flag(x, string(name))

	if f != nil {
		return nil, f
	}

	if result.Mitigated {
		return nil, conflict.Format("flag already mitigated: %s", name)
	}

	result.Mitigated = true
	result.Mitigation = mitigation

	if g := s.store.Save(x, result); g != nil {
		return nil, g
	}

	return result, nil
}
