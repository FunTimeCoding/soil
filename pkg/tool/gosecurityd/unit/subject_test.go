package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
	"testing"
)

func TestSubjectKindReadsEveryForm(t *testing.T) {
	for _, v := range [][2]string{
		{"CVE-2099-00001", "vulnerability"},
		{"upgrade:bookworm:victor", "upgrade"},
		{"upgrade:bookworm:linux (backports)", "upgrade"},
		{"release:juliett", "release"},
		{"reboot:foxtrot", "reboot"},
		{"kernel:echo", "kernel"},
		{"kernel:", ""},
		{"upgrade:bookworm", ""},
		{"upgrade::victor", ""},
		{"upgrade:bookworm:", ""},
		{"release:", ""},
		{"bogus:alfa", ""},
		{"juliett", ""},
	} {
		assert.String(t, v[1], remediation_subject.Subject(v[0]).Kind())
	}

	assert.True(
		t,
		validation.Is(remediation_subject.Subject("juliett").Check()),
	)
	assert.FatalOnError(
		t,
		remediation_subject.Subject("reboot:foxtrot").Check(),
	)
	assert.String(
		t,
		"upgrade:bookworm:victor",
		string(remediation_subject.Upgrade("bookworm", "victor")),
	)
	assert.String(
		t,
		"release:golf",
		string(remediation_subject.Host(constant.RemediationRelease, "golf")),
	)
}
