package remediation

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
)

func classify(
	s *system_result.Summary,
	f *system_result.Finding,
) remediation_subject.Subject {
	switch {
	case f.Urgency == constant.Unimportant:
		return ""
	case s.Coverage == constant.CoverageTracked:
		return remediation_subject.Host(constant.RemediationRelease, s.Name)
	case f.Reboot:
		return remediation_subject.Host(constant.RemediationReboot, s.Name)
	case f.Upgradable:
		return remediation_subject.Upgrade(s.Release, f.Label())
	case f.UnreachableKernel():
		return remediation_subject.Host(constant.RemediationKernel, s.Name)
	}

	return remediation_subject.Subject(f.Vulnerability)
}
