package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_selection"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/unit/security_tester"
	vulnerabilityConstant "github.com/funtimecoding/soil/pkg/vulnerability/constant"
	"testing"
	"time"
)

func TestSupportedSystemWithFixedPackageIsClean(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("tango", "trixie", "8.6.1-1", "")
	d, e := o.System().Detail(t.Context(), "tango")
	assert.NoError(t, e)
	assert.String(t, "supported", d.Summary.Coverage)
	assert.True(t, d.Summary.Checked)
	assert.False(t, d.Summary.Stale)
	assert.False(t, d.Summary.TrackerStale)
	assert.True(t, d.Summary.Clean)
	assert.Count(t, 0, d.Findings)
}

func TestStaleSnapshotIsNotClean(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("oscar", "trixie", "8.6.1-1", "")
	o.Later = constant.SnapshotMaximumAge + time.Hour
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	d, e := o.System().Detail(t.Context(), "oscar")
	assert.NoError(t, e)
	assert.True(t, d.Summary.Checked)
	assert.True(t, d.Summary.Stale)
	assert.False(t, d.Summary.TrackerStale)
	assert.Count(t, 0, d.Findings)
	assert.False(t, d.Summary.Clean)
}

func TestStaleTrackerIsNotClean(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("papa", "trixie", "8.6.1-1", "")
	o.Later = constant.TrackerMaximumAge + time.Hour
	d, e := o.System().Detail(t.Context(), "papa")
	assert.NoError(t, e)
	assert.True(t, d.Summary.Checked)
	assert.False(t, d.Summary.Stale)
	assert.True(t, d.Summary.TrackerStale)
	assert.Count(t, 0, d.Findings)
	assert.False(t, d.Summary.Clean)
}

func TestStaleSnapshotOnUntrackedReleaseIsMarked(t *testing.T) {
	o := security_tester.New(t)
	o.PutFixturePackage("quebec", "lima", "8.1.1alpha+20120614-2", "")
	o.Later = constant.SnapshotMaximumAge + time.Hour
	d, e := o.System().Detail(t.Context(), "quebec")
	assert.NoError(t, e)
	assert.True(t, d.Summary.Stale)
	assert.False(t, d.Summary.TrackerStale)
	assert.True(t, d.Summary.TrackerVerified.IsZero())
}

func TestOlderPackageOnSupportedSystemIsFinding(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("uniform", "trixie", "8.4.0-1", "8.6.1-1")
	d, e := o.System().Detail(t.Context(), "uniform")
	assert.NoError(t, e)
	assert.False(t, d.Summary.Clean)
	assert.Count(t, 1, d.Findings)
	f := d.Findings[0]
	assert.String(t, "CVE-2099-00001", f.Vulnerability)
	assert.String(t, "debian", f.Fix)
	assert.String(t, "8.6.1-1", f.Fixed)
	assert.String(t, "8.4.0-1", f.Installed)
	assert.True(t, f.Upgradable)
	assert.Integer(t, 1, d.Summary.Upgradable)
}

func TestOpenStatusIsFindingWithoutFix(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedStatus(
		vulnerabilityConstant.FixtureIdentifier,
		"tango-utils",
		"trixie",
		vulnerabilityConstant.DebianOpen,
		"",
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("victor", "trixie", "8.8.1-1", "")
	d, e := o.System().Detail(t.Context(), "victor")
	assert.NoError(t, e)
	assert.Count(t, 1, d.Findings)
	assert.String(t, "no fix", d.Findings[0].Fix)
	assert.Integer(t, 1, d.Summary.NoFix)
	assert.False(t, d.Summary.Clean)
}

func TestNeverAffectedReleaseHasNoFinding(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("whiskey", "bookworm", "8.4.1-1", "")
	d, e := o.System().Detail(t.Context(), "whiskey")
	assert.NoError(t, e)
	assert.Count(t, 0, d.Findings)
	assert.True(t, d.Summary.Clean)
}

func TestTrackedUnsupportedReleaseIsNeverClean(t *testing.T) {
	o := security_tester.New(t)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("xray", "bullseye", "8.2.5-2.1~deb11u1", "")
	d, e := o.System().Detail(t.Context(), "xray")
	assert.NoError(t, e)
	assert.String(t, "unsupported, tracked", d.Summary.Coverage)
	assert.True(t, d.Summary.Checked)
	assert.Count(t, 0, d.Findings)
	assert.False(t, d.Summary.Clean)
}

func TestFixOnTrackedReleaseIsPaidOnly(t *testing.T) {
	o := security_tester.New(t)
	o.ExtendedTracker.SeedStatus(
		vulnerabilityConstant.FixtureIdentifier,
		"tango-utils",
		"bullseye",
		vulnerabilityConstant.DebianResolved,
		"8.2.5-2.1~deb11u9",
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("yankee", "bullseye", "8.2.5-2.1~deb11u1", "")
	d, e := o.System().Detail(t.Context(), "yankee")
	assert.NoError(t, e)
	assert.Count(t, 1, d.Findings)
	assert.String(t, "paid support only", d.Findings[0].Fix)
	assert.False(t, d.Findings[0].Upgradable)
	assert.Integer(t, 1, d.Summary.PaidOnly)
}

func TestFixInCandidateOnTrackedReleaseIsNotPaidOnly(t *testing.T) {
	o := security_tester.New(t)
	o.ExtendedTracker.SeedStatus(
		vulnerabilityConstant.FixtureIdentifier,
		"tango-utils",
		"bullseye",
		vulnerabilityConstant.DebianResolved,
		"8.2.5-2.1~deb11u9",
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage(
		"yankee",
		"bullseye",
		"8.2.5-2.1~deb11u1",
		"8.2.5-2.1~deb11u9",
	)
	d, e := o.System().Detail(t.Context(), "yankee")
	assert.NoError(t, e)
	assert.Count(t, 1, d.Findings)
	assert.String(t, "debian", d.Findings[0].Fix)
	assert.True(t, d.Findings[0].Upgradable)
	assert.Integer(t, 0, d.Summary.PaidOnly)
	assert.Integer(t, 1, d.Summary.Upgradable)
}

func TestBoardCountsCoverageAndFilters(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	o.ExtendedTracker.SeedStatus(
		vulnerabilityConstant.FixtureIdentifier,
		"tango-utils",
		"bullseye",
		vulnerabilityConstant.DebianOpen,
		"",
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("tango", "trixie", "8.6.1-1", "")
	o.PutFixturePackage("uniform", "trixie", "8.4.0-1", "8.6.1-1")
	o.PutFixturePackage("xray", "bullseye", "8.2.5-2.1~deb11u1", "")
	o.PutFixturePackage("zulu", "lima", "8.1.1alpha+20120614-2", "")
	b, e := o.System().Board(t.Context(), system_selection.New())
	assert.NoError(t, e)
	assert.Integer(t, 4, b.Total)
	assert.Integer(t, 2, b.Supported)
	assert.Integer(t, 1, b.Tracked)
	assert.Integer(t, 1, b.Untracked)
	assert.Integer(t, 1, b.Upgradable)
	assert.Integer(t, 0, b.Stale)
	assert.Integer(t, 1, b.Fixable)
	assert.Integer(t, 1, b.Unfixable)
	assert.Count(t, 4, b.Rows)
	assert.String(t, "uniform", b.Rows[0].Name)
	tracked, f := o.System().Board(
		t.Context(),
		system_selection.New().WithCoverage(constant.ShowTracked),
	)
	assert.NoError(t, f)
	assert.Count(t, 1, tracked.Rows)
	assert.String(t, "xray", tracked.Rows[0].Name)
	assert.Integer(t, 1, tracked.Total)
	assert.Integer(t, 1, tracked.Tracked)
	assert.Integer(t, 0, tracked.Supported)
	c, h := o.System().Facets(
		t.Context(),
		system_selection.New().WithCoverage(constant.ShowTracked),
	)
	assert.NoError(t, h)
	assert.Integer(t, 4, c.Coverage[""])
	assert.Integer(t, 2, c.Coverage[constant.ShowSupported])
	assert.Integer(t, 1, c.Coverage[constant.ShowTracked])
	assert.Integer(t, 1, c.Coverage[constant.ShowUntracked])
	_, g := o.System().Board(
		t.Context(),
		system_selection.New().WithCoverage("bogus"),
	)
	assert.True(t, validation.Is(g))
}

func TestPackagesGroupFindingsBySourceAndFix(t *testing.T) {
	o := security_tester.New(t)

	for _, v := range [][4]string{
		{
			vulnerabilityConstant.FixtureIdentifier,
			"tango-utils",
			vulnerabilityConstant.DebianResolved,
			"8.6.1-1",
		},
		{
			"CVE-2099-10001",
			"tango-utils",
			vulnerabilityConstant.DebianResolved,
			"8.6.2-1",
		},
		{"CVE-2099-10002", "romeo", vulnerabilityConstant.DebianOpen, ""},
		{
			"CVE-2099-10003",
			"sierra",
			vulnerabilityConstant.DebianResolved,
			"2.0-1",
		},
	} {
		o.SecurityTracker.SeedStatus(v[0], v[1], "trixie", v[2], v[3])
	}

	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	assert.NoError(
		t,
		o.System().Put(
			t.Context(),
			system.New("victor", "trixie", 0),
			[]installed_package.Package{
				*installed_package.New(
					"libtango5",
					"8.4.0-1",
					"tango-utils",
					"8.4.0-1",
					"8.6.2-1",
				),
				*installed_package.New("romeo", "1.0-1", "romeo", "1.0-1", ""),
				*installed_package.New("sierra", "1.0-1", "sierra", "1.0-1", ""),
			},
		),
	)
	p, e := o.System().Packages(t.Context(), "victor", 0)
	assert.NoError(t, e)
	assert.Count(t, 1, p.Upgrade)
	assert.String(t, "tango-utils", p.Upgrade[0].Source)
	assert.Count(t, 2, p.Upgrade[0].Vulnerabilities)
	assert.String(t, "8.6.2-1", p.Upgrade[0].Fixed)
	assert.String(t, "8.6.2-1", p.Upgrade[0].Candidate)
	assert.Count(t, 1, p.Pending)
	assert.String(t, "sierra", p.Pending[0].Source)
	assert.Count(t, 1, p.Open)
	assert.String(t, "romeo", p.Open[0].Source)
	assert.Count(t, 0, p.Paid)
	_, f := o.System().Packages(t.Context(), "whiskey", 0)
	assert.True(t, not_found.Is(f))
}

func TestPackagesPutPaidOnlyFixUnderPaid(t *testing.T) {
	o := security_tester.New(t)
	o.ExtendedTracker.SeedStatus(
		vulnerabilityConstant.FixtureIdentifier,
		"tango-utils",
		"bullseye",
		vulnerabilityConstant.DebianResolved,
		"8.2.5-2.1~deb11u9",
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("xray", "bullseye", "8.2.5-2.1~deb11u1", "")
	p, e := o.System().Packages(t.Context(), "xray", 0)
	assert.NoError(t, e)
	assert.Count(t, 1, p.Paid)
	assert.Count(t, 0, p.Open)
	assert.Count(t, 0, p.Upgrade)
}

func TestUntrackedReleaseIsNeverClean(t *testing.T) {
	o := security_tester.New(t)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("zulu", "lima", "8.1.1alpha+20120614-2", "")
	d, e := o.System().Detail(t.Context(), "zulu")
	assert.NoError(t, e)
	assert.String(t, "unsupported, untracked", d.Summary.Coverage)
	assert.False(t, d.Summary.Checked)
	assert.False(t, d.Summary.Clean)
}

func TestSupportedReleaseIsNotCleanBeforeTrackerLoads(t *testing.T) {
	o := security_tester.New(t)
	o.PutFixturePackage("alfa", "trixie", "8.6.1-1", "")
	d, e := o.System().Detail(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.String(t, "supported", d.Summary.Coverage)
	assert.False(t, d.Summary.Checked)
	assert.False(t, d.Summary.Clean)
}

func TestCachedDetailFollowsNewSnapshot(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	s := o.System()
	o.PutFixturePackage("whiskey", "trixie", "8.4.0-1", "")
	before, e := s.Detail(t.Context(), "whiskey")
	assert.NoError(t, e)
	assert.Count(t, 1, before.Findings)
	o.PutFixturePackage("whiskey", "trixie", "8.6.1-1", "")
	after, f := s.Detail(t.Context(), "whiskey")
	assert.NoError(t, f)
	assert.Count(t, 0, after.Findings)
}

func TestCachedDetailFollowsTrackerChange(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.Modify(
		time.Date(2026, time.November, 19, 8, 0, 0, 0, time.UTC),
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	s := o.System()
	o.PutFixturePackage("xray", "trixie", "8.4.0-1", "")
	before, e := s.Detail(t.Context(), "xray")
	assert.NoError(t, e)
	assert.Count(t, 0, before.Findings)
	o.SecurityTracker.SeedKnown()
	o.SecurityTracker.Modify(
		time.Date(2026, time.November, 19, 9, 0, 0, 0, time.UTC),
	)
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	after, f := s.Detail(t.Context(), "xray")
	assert.NoError(t, f)
	assert.Count(t, 1, after.Findings)
}

func TestCachedDetailKeepsAgeCurrent(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	s := o.System()
	o.PutFixturePackage("yankee", "trixie", "8.6.1-1", "")
	before, e := s.Detail(t.Context(), "yankee")
	assert.NoError(t, e)
	assert.True(t, before.Summary.Clean)
	o.Later = constant.TrackerMaximumAge + time.Hour
	after, f := s.Detail(t.Context(), "yankee")
	assert.NoError(t, f)
	assert.True(t, after.Summary.TrackerStale)
	assert.False(t, after.Summary.Clean)
}

func TestSnapshotReplacesPackages(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("bravo", "trixie", "8.4.0-1", "")
	o.PutFixturePackage("bravo", "trixie", "8.6.1-1", "")
	d, e := o.System().Detail(t.Context(), "bravo")
	assert.NoError(t, e)
	assert.Count(t, 0, d.Findings)
	summaries, f := o.System().Summaries(t.Context(), 0)
	assert.NoError(t, f)
	assert.Count(t, 1, summaries)
}

func TestMalformedSnapshotIsValidation(t *testing.T) {
	s := security_tester.New(t).System()
	assert.True(
		t,
		validation.Is(
			s.Put(t.Context(), system.New("../charlie", "trixie", 0), nil),
		),
	)
	assert.True(
		t,
		validation.Is(s.Put(t.Context(), system.New("charlie", "", 0), nil)),
	)
}

func TestEmptySnapshotOnTrackedReleaseIsRefused(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	e := o.System().Put(t.Context(), system.New("echo", "trixie", 0), nil)
	assert.True(t, validation.Is(e))
	_, f := o.System().Detail(t.Context(), "echo")
	assert.True(t, not_found.Is(f))
	assert.NoError(
		t,
		o.System().Put(t.Context(), system.New("echo", "lima", 0), nil),
	)
}

func TestPackageWithoutSourceIsRefused(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))

	for _, p := range []*installed_package.Package{
		installed_package.New("libtango5", "8.4.0-1", "", "8.4.0-1", ""),
		installed_package.New("libtango5", "8.4.0-1", "tango-utils", "", ""),
	} {
		e := o.System().Put(
			t.Context(),
			system.New("foxtrot", "trixie", 0),
			[]installed_package.Package{*p},
		)
		assert.True(t, validation.Is(e))
	}

	_, f := o.System().Detail(t.Context(), "foxtrot")
	assert.True(t, not_found.Is(f))
}

func TestDeletedSystemIsGone(t *testing.T) {
	o := security_tester.New(t)
	o.PutFixturePackage("delta", "trixie", "8.6.1-1", "")
	assert.NoError(t, o.System().Delete(t.Context(), "delta"))
	_, e := o.System().Detail(t.Context(), "delta")
	assert.True(t, not_found.Is(e))
	assert.True(t, not_found.Is(o.System().Delete(t.Context(), "delta")))
}

func TestGroupsCountSystemsPerVulnerability(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	o.PutFixturePackage("echo", "trixie", "8.4.0-1", "8.6.1-1")
	o.PutFixturePackage("foxtrot", "trixie", "8.4.0-1", "")
	o.PutFixturePackage("golf", "trixie", "8.6.1-1", "")
	groups, e := o.System().Groups(t.Context(), 0)
	assert.NoError(t, e)
	assert.Count(t, 1, groups)
	assert.String(t, "CVE-2099-00001", groups[0].Vulnerability)
	assert.Strings(t, []string{"echo", "foxtrot"}, groups[0].Systems)
	assert.Integer(t, 2, groups[0].Count.Systems)
	assert.Integer(t, 1, groups[0].Count.Upgrade)
	assert.Integer(t, 1, groups[0].Count.Pending)
}

func TestGroupsCountSystemOncePerVulnerability(t *testing.T) {
	o := security_tester.New(t)

	for _, source := range []string{"tango-utils", "romeo"} {
		o.SecurityTracker.SeedStatus(
			vulnerabilityConstant.FixtureIdentifier,
			source,
			"trixie",
			vulnerabilityConstant.DebianOpen,
			"",
		)
	}

	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	assert.NoError(
		t,
		o.System().Put(
			t.Context(),
			system.New("sierra", "trixie", 0),
			[]installed_package.Package{
				*installed_package.New(
					"libtango5",
					"8.8.1-1",
					"tango-utils",
					"8.8.1-1",
					"",
				),
				*installed_package.New("romeo", "1.0-1", "romeo", "1.0-1", ""),
			},
		),
	)
	d, e := o.System().Detail(t.Context(), "sierra")
	assert.NoError(t, e)
	assert.Count(t, 2, d.Findings)
	groups, f := o.System().Groups(t.Context(), 0)
	assert.NoError(t, f)
	assert.Count(t, 1, groups)
	assert.Strings(t, []string{"sierra"}, groups[0].Systems)
	assert.Integer(t, 1, groups[0].Count.Systems)
	assert.Integer(t, 1, groups[0].Count.Open)
}

func TestSummariesSortByPriorityThenFindings(t *testing.T) {
	o := security_tester.New(t)
	o.SecurityTracker.SeedKnown()
	assert.Count(t, 0, o.Debian().Refresh(t.Context()))
	s := o.System()
	fixed := []installed_package.Package{
		*installed_package.New(
			"libtango5",
			"8.6.1-1",
			"tango-utils",
			"8.6.1-1",
			"",
		),
	}
	assert.NoError(
		t,
		s.Put(t.Context(), system.New("hotel", "trixie", 2), fixed),
	)
	assert.NoError(
		t,
		s.Put(t.Context(), system.New("india", "trixie", 1), fixed),
	)
	o.PutFixturePackage("juliett", "trixie", "8.4.0-1", "")
	summaries, e := s.Summaries(t.Context(), 0)
	assert.NoError(t, e)
	assert.String(t, "juliett", summaries[0].Name)
	assert.String(t, "india", summaries[1].Name)
	assert.String(t, "hotel", summaries[2].Name)
}
