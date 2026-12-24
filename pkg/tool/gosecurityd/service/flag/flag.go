package flag

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

func (s *Service) Flag(
	x context.Context,
	name remediation_subject.Subject,
	note string,
) (*flag.Flag, error) {
	if e := name.Check(); e != nil {
		return nil, e
	}

	result, f := s.store.Flag(x, string(name))

	if f != nil && !not_found.Is(f) {
		return nil, f
	}

	if f == nil && !result.Mitigated {
		return nil, conflict.Exists(constant.FlagKind, string(name))
	}

	if f != nil {
		result = flag.Stub()
		result.Subject = string(name)
	}

	if name.Kind() == constant.RemediationVulnerability {
		v, g := s.vulnerability.Vulnerability(x, string(name))

		if g != nil && !not_found.Is(g) {
			return nil, g
		}

		if g == nil {
			result.Severity = v.Severity
			result.Score = v.Score
		}
	}

	result.Note = note
	result.Mitigated = false
	result.Mitigation = ""

	if f != nil {
		if h := s.store.Create(x, result); h != nil {
			return nil, h
		}

		return result, nil
	}

	if i := s.store.Save(x, result); i != nil {
		return nil, i
	}

	return result, nil
}
