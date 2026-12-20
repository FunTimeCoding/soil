package overview

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/overview_result"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
)

func (s *Service) row(f *flag.Flag) *overview_result.Row {
	if remediation_subject.Subject(f.Subject).Kind() != constant.RemediationVulnerability {
		return overview_result.NewRow(f, nil, nil, "")
	}

	d, e := s.debian.Status(f.Subject, "")

	return overview_result.NewRow(f, d, e, fix(d, e))
}
