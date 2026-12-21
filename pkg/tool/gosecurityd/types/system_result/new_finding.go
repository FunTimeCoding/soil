package system_result

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/vulnerability/debian/status"
)

func NewFinding(
	s *status.Status,
	p *installed_package.Package,
) *Finding {
	return &Finding{
		Vulnerability: s.Identifier,
		Package:       p.Name,
		Source:        p.Source,
		Installed:     p.SourceVersion,
		Candidate:     p.Candidate,
		Urgency:       s.Urgency,
		Fix:           constant.FindingNone,
	}
}
