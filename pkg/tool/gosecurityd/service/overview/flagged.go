package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/overview_result"

func (s *Service) Flagged(
	x context.Context,
	name remediation_subject.Subject,
) (*overview_result.Row, error) {
	f, e := s.flag.Flagged(x, name)

	if e != nil {
		return nil, e
	}

	return s.row(f), nil
}
