package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_selection"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"slices"
	"testing"
	"time"
)

func TestRemediationConcernsShowAfterThreeDays(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	now := time.Now()
	o.SeedStartTimes(
		now.Add(-71*time.Hour),
		"upgrade:trixie:linux",
		"reboot:foxtrot",
	)
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.Integer(t, 0, len(r.Unchecked))
	o.Later = 2 * time.Hour
	r = s.ConcernTracker().Report()
	assert.Count(t, 2, r.Concerns)
	reboot := r.Concerns[0]
	assert.String(t, "overdue_reboot", reboot.Kind)
	assert.String(t, "reboot:foxtrot", reboot.Subject)
	assert.String(t, "reboot foxtrot", reboot.Reason)
	assert.String(t, "https://security.example/remediation", reboot.Link)
	assert.True(t, reboot.StartTime.Equal(now.Add(-71*time.Hour)))
	upgrade := r.Concerns[1]
	assert.String(t, "overdue_upgrade", upgrade.Kind)
	assert.String(t, "upgrade linux on hotel", upgrade.Reason)
	assert.String(t, "https://security.example/remediation", r.Page)
}

func TestRemediationConcernsSkipOtherKinds(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	o.Later = 4 * 24 * time.Hour
	var subjects []string

	for _, c := range s.ConcernTracker().Report().Concerns {
		subjects = append(subjects, c.Subject)
	}

	assert.Strings(
		t,
		[]string{
			"reboot:foxtrot",
			"upgrade:trixie:linux",
			"upgrade:trixie:tango-utils",
		},
		subjects,
	)
}

func TestRemediationConcernsUncheckedBeforeFirstRead(t *testing.T) {
	s := security_tester.New(t).RemediationConcern()
	r := s.ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.String(t, "not read yet", r.Unchecked[constant.OverdueReboot])
	assert.String(t, "not read yet", r.Unchecked[constant.OverdueUpgrade])
	assert.Duration(t, 30*time.Second, s.Interval())
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Integer(t, 0, len(s.ConcernTracker().Report().Unchecked))
	assert.Duration(t, 5*time.Minute, s.Interval())
}

func TestMissingTrackerPreservesStartTime(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	start := time.Now().Add(-100 * time.Hour)
	o.SeedStartTimes(start, "reboot:foxtrot")
	o.UnloadTrackers()
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.String(
		t,
		"security tracker not loaded yet",
		s.ConcernTracker().Report().Unchecked[constant.OverdueReboot],
	)
	assert.Duration(t, 30*time.Second, s.Interval())
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	s = o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.True(t, r.Concerns[0].StartTime.Equal(start))
}

func TestNewerKernelPreservesStartTime(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	start := time.Now().Add(-100 * time.Hour)
	o.SeedStartTimes(start, "reboot:foxtrot")
	o.InstallKernel("foxtrot", "9.12.1", "9.12.1", "9.12.2", "9.12.3")
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.True(t, r.Concerns[0].StartTime.Equal(start))
	assert.String(t, "reboot foxtrot", r.Concerns[0].Reason)
	o.InstallKernel("foxtrot", "9.12.3", "9.12.1", "9.12.2", "9.12.3")
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Count(t, 0, s.ConcernTracker().Report().Concerns)
	o.InstallKernel("foxtrot", "9.12.1", "9.12.1", "9.12.2")
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Count(t, 0, s.ConcernTracker().Report().Concerns)
}

func TestStaleHostSkippedWithStartTimePreserved(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	start := time.Now().Add(-100 * time.Hour)
	o.SeedStartTimes(start, "reboot:foxtrot")
	s := o.RemediationConcern()
	o.Later = constant.SnapshotMaximumAge + time.Hour
	assert.Count(t, 0, s.Refresh(t.Context()))
	r := s.ConcernTracker().Report()
	assert.Count(t, 0, r.Concerns)
	assert.Integer(t, 0, len(r.Unchecked))
	o.Later = 0
	assert.Count(t, 0, s.Refresh(t.Context()))
	r = s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.True(t, r.Concerns[0].StartTime.Equal(start))
}

func TestAddressedRemediationIsNoConcern(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	o.SeedStartTimes(time.Now().Add(-100*time.Hour), "reboot:foxtrot")
	_, e := o.Flag().Flag(t.Context(), "reboot:foxtrot", "")
	assert.NoError(t, e)
	_, f := o.Flag().Mitigate(t.Context(), "reboot:foxtrot", "accepted")
	assert.NoError(t, f)
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	assert.Count(t, 0, s.ConcernTracker().Report().Concerns)
}

func TestFailedRefreshReturnsLastConcerns(t *testing.T) {
	o := security_tester.New(t).RemediationFleet()
	o.SeedStartTimes(time.Now().Add(-100*time.Hour), "reboot:foxtrot")
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.Count(t, 1, s.Refresh(x))
	r := s.ConcernTracker().Report()
	assert.Count(t, 1, r.Concerns)
	assert.StringContains(
		t,
		"context canceled",
		r.Unchecked[constant.OverdueReboot],
	)
}

func TestUpgradeBelowCriticalIsNoConcern(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedStatus(
		"CVE-2099-20008",
		"sierra",
		"trixie",
		vulnerabilityConstant.DebianResolved,
		"2.0-1",
	)
	o.NationalDatabase.SeedScore(
		"CVE-2099-20008",
		8.9,
		"HIGH",
		time.Now().Add(-time.Hour),
	)
	o.RemediationFleet()
	assert.NoError(
		t,
		o.System().Put(
			t.Context(),
			system.New("india", "trixie", 0),
			[]installed_package.Package{
				*installed_package.New(
					"sierra",
					"1.0-1",
					"sierra",
					"1.0-1",
					"2.0-1",
				),
			},
		),
	)
	l, e := o.Remediation().List(t.Context(), system_selection.New())
	assert.NoError(t, e)
	assert.True(
		t,
		slices.Contains(o.Subjects(l.Items), "upgrade:trixie:sierra"),
	)
	s := o.RemediationConcern()
	assert.Count(t, 0, s.Refresh(t.Context()))
	o.Later = 4 * 24 * time.Hour
	r := s.ConcernTracker().Report()
	assert.Count(t, 3, r.Concerns)

	for _, c := range r.Concerns {
		assert.StringNotContains(t, "sierra", c.Subject)
	}
}
