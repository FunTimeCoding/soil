package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"testing"
)

func TestCreatingFlaggedVulnerabilityAgainIsConflict(t *testing.T) {
	s := security_tester.New(t).Store()
	first := flag.Stub()
	first.Subject = vulnerabilityConstant.FixtureIdentifier
	assert.NoError(t, s.Create(t.Context(), first))
	second := flag.Stub()
	second.Subject = vulnerabilityConstant.FixtureIdentifier
	e := s.Create(t.Context(), second)
	assert.True(t, conflict.Is(e))
	assert.String(t, "flag already exists: CVE-2099-00001", e.Error())
}

func TestFlagRacingAnotherSubmitIsConflict(t *testing.T) {
	o := security_tester.New(t)
	o.NationalDatabase.Hook(
		func() {
			competing := flag.Stub()
			competing.Subject = vulnerabilityConstant.FixtureIdentifier
			assert.NoError(t, o.Store().Create(t.Context(), competing))
		},
	)
	_, e := o.Flag().Flag(
		t.Context(),
		vulnerabilityConstant.FixtureIdentifier,
		"",
	)
	assert.True(t, conflict.Is(e))
}
