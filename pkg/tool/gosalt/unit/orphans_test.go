package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"github.com/funtimecoding/soil/pkg/salt/types/orphan_report"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/render_failure"
	"github.com/funtimecoding/soil/pkg/salt/types/silent_edge"
	"github.com/funtimecoding/soil/pkg/salt/types/top_entry"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestOrphansReportsDanglingRequisitesAndUnparsedStates(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "requisite"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Any(
		t,
		[]*dangling_requisite.Requisite{
			dangling_requisite.New("alpha", "alpha_service", "pkg", "india", 15),
			dangling_requisite.New(
				"alpha",
				"alpha_service",
				"service",
				"charlie_file",
				16,
			),
		},
		r.DanglingRequisites,
	)
	assert.Any(
		t,
		[]*parse_failure.Failure{
			parse_failure.New(
				"broken",
				`line 6 column 20: expected "}}", got "mike"`,
			),
		},
		r.Unparsed,
	)
	assert.Strings(t, []string{"broken"}, r.Unreached)
	assert.Strings(
		t,
		[]string{"files/unused.conf", "files/used.conf"},
		r.UnreachedFiles,
	)
}

func TestOrphansRefusesUnparsedReachedFile(t *testing.T) {
	output, message, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "unparsed"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "", output)
	assert.String(
		t,
		"analysis incomplete, reached files do not parse: bravo (line 4 column 4: tag with not supported, got \"with\")\n",
		message,
	)
}

func TestOrphansRefusesUnparsedTop(t *testing.T) {
	output, message, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "unparsed_top"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "", output)
	assert.String(
		t,
		"analysis incomplete, reached files do not parse: top (line 3 column 4: tag with not supported, got \"with\")\n",
		message,
	)
}

func TestOrphansRefusesUnsupportedTopEntry(t *testing.T) {
	output, message, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "top_subfilter"),
	)
	assert.Integer(t, 1, code)
	assert.String(t, "", output)
	assert.String(
		t,
		"analysis incomplete, reached files do not parse: top (line 4 column 5: top entry not supported, got \"- subfilter:\")\n",
		message,
	)
}

func TestOrphansReadsTopItemForms(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "top_forms"),
		"--facts",
		fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Integer(t, 4, r.Summary.Reached)
	assert.Strings(t, []string{"hidden"}, r.Unreached)
	assert.Strings(t, []string{"staging"}, r.DeadEnvironments)
	assert.Count(t, 0, r.IdleEntries)
	assert.Count(t, 0, r.Unrendered)
}

func TestOrphansEvaluatesTopConditions(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "top_condition"),
		"--facts",
		fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Any(
		t,
		[]*top_entry.Entry{
			{
				Environment: "base",
				Target:      "db12*",
				Match:       "compound",
				State:       "release",
				Live:        true,
			},
			{
				Environment: "base",
				Target:      "web2*",
				Match:       "compound",
				State:       "legacy",
				Live:        true,
			},
		},
		r.IdleEntries,
	)
	assert.Strings(t, []string{"legacy", "release"}, r.Unrendered)
	assert.Count(t, 0, r.Unreached)
}

func TestOrphansReportsIdleEntries(t *testing.T) {
	directory := fixture.Path(systemConstant.SaltPath, "target")
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		directory,
		"--facts",
		fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
		"--facts",
		fixture.Path(systemConstant.SaltPath, "minion_facts", "second.json"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Any(
		t,
		[]*top_entry.Entry{
			{
				Environment: "base",
				Target:      "cache[0-9]+",
				Match:       "pcre",
				State:       "cache",
				Live:        true,
			},
			{
				Environment: "base",
				Target:      "roles:cache",
				Match:       "grain",
				State:       "cache",
				Live:        true,
			},
		},
		r.IdleEntries,
	)
	assert.Strings(t, []string{"cache", "cacheonly"}, r.Unrendered)
	assert.Integer(t, 2, r.Summary.IdleEntries)
	assert.Integer(t, 2, r.Summary.Unrendered)
	assert.Count(t, 0, r.Unreached)
	output, _, code = command_tester.New(t).Run(
		"orphans",
		"--directory",
		directory,
	)
	assert.Integer(t, 0, code)
	notation.MustDecode(output, &r, false)
	assert.Count(t, 0, r.IdleEntries)
	assert.Count(t, 0, r.Unrendered)
}

func TestOrphansReportsEvaluatedEdges(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "evaluation"),
		"--facts",
		fixture.Path(systemConstant.SaltPath, "minion_facts", "first.json"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Any(
		t,
		[]*silent_edge.Edge{
			silent_edge.New("common", "include", "jessie", 6, 4),
			silent_edge.New("common", "include", "old.{{}}", 7, 4),
			silent_edge.New("common", "state", "stretch_package", 13, 4),
		},
		r.NeverFires,
	)
	assert.Any(
		t,
		[]*render_failure.Failure{
			render_failure.New("ubuntu", []string{"db12.host"}),
		},
		r.Fails,
	)
	assert.Strings(t, []string{"extra", "jessie", "old.debian"}, r.Unrendered)
	assert.Strings(
		t,
		[]string{"dynamic.kvm", "old.debian", "pattern.xen"},
		r.Possible,
	)
	assert.Count(t, 0, r.Unparsed)
	assert.Count(t, 0, r.Unreached)
}

func TestOrphansReportsLiveEnvironments(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Strings(t, []string{"orphan", "stagingonly"}, r.Unreached)
	assert.Strings(
		t,
		[]string{"unused/draft.txt", "unused/notes.txt"},
		r.UnreachedFiles,
	)
	assert.Strings(
		t,
		[]string{"helpers.gamma", "service.alpha", "service.beta"},
		r.Possible,
	)
	assert.Strings(t, []string{"absent"}, r.Missing)
	assert.Strings(t, []string{"staging"}, r.DeadEnvironments)
	assert.Integer(t, 5, r.Summary.Reached)
	assert.Integer(t, 3, r.Summary.Possible)
	assert.Integer(t, 2, r.Summary.Unreached)
	assert.Integer(t, 1, r.Summary.Missing)
	assert.Integer(t, 2, r.Summary.UnreachedFiles)
}

func TestOrphansReportsDanglingReferencesFromUnreachedStates(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "dangling"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Count(t, 0, r.Missing)
	assert.Strings(t, []string{"leftover", "stale"}, r.Unreached)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("stale", "vanished")},
		r.DanglingStates,
	)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("stale", "gone/gone.conf")},
		r.DanglingFiles,
	)
}

func TestOrphansCountsPillarFiles(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
		"--pillar",
		fixture.Path(systemConstant.SaltPath, "pillar_root"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Strings(t, []string{"unused/draft.txt"}, r.UnreachedFiles)
}

func TestOrphansMergesDirectories(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "secret"),
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Count(t, 0, r.Missing)
	assert.Strings(t, []string{"stagingonly"}, r.Unreached)
}

func TestOrphansHonoursEnvironmentFlag(t *testing.T) {
	output, _, code := command_tester.New(t).Run(
		"orphans",
		"--directory",
		fixture.Path(systemConstant.SaltPath, "state"),
		"--environment",
		"base,prod,staging",
	)
	assert.Integer(t, 0, code)
	var r orphan_report.Report
	notation.MustDecode(output, &r, false)
	assert.Strings(t, []string{"orphan"}, r.Unreached)
	assert.Count(t, 0, r.DeadEnvironments)
}
