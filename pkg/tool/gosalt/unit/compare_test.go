package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling"
	"github.com/funtimecoding/soil/pkg/salt/types/dangling_requisite"
	"github.com/funtimecoding/soil/pkg/salt/types/parse_failure"
	"github.com/funtimecoding/soil/pkg/tool/gosalt/unit/command_tester"
	"testing"
)

func TestCompareFlagsIncludeOfDeletedState(t *testing.T) {
	r := command_tester.New(t).Compare(
		"dangling",
		"stale/init.sls",
		"stale/stale.conf",
	)
	assert.False(t, r.Clean)
	assert.Strings(t, []string{"stale"}, r.DeletedStates)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("leftover", "stale")},
		r.NewDanglingStates,
	)
}

func TestCompareAcceptsWholeRemoval(t *testing.T) {
	r := command_tester.New(t).Compare(
		"dangling",
		"leftover.sls",
		"stale/init.sls",
		"stale/stale.conf",
	)
	assert.True(t, r.Clean)
	assert.Strings(t, []string{"leftover", "stale"}, r.DeletedStates)
	assert.Integer(t, 0, r.After.DanglingStates)
	assert.Integer(t, 0, r.After.DanglingFiles)
}

func TestCompareFlagsDeletedUsedFile(t *testing.T) {
	r := command_tester.New(t).Compare("dangling", "stale/shared.conf")
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.DeletedStates)
	assert.Any(
		t,
		[]*dangling.Dangling{dangling.New("keeper", "stale/shared.conf")},
		r.NewDanglingFiles,
	)
}

func TestCompareFlagsRequisitesOfDeletedDeclarations(t *testing.T) {
	r := command_tester.New(t).Compare("requisite", "bravo.sls")
	assert.False(t, r.Clean)
	assert.Any(
		t,
		[]*dangling_requisite.Requisite{
			dangling_requisite.New(
				"alpha",
				"alpha_service",
				"pkg",
				"bravo-package",
				9,
			),
			dangling_requisite.New(
				"alpha",
				"alpha_service",
				"id",
				"charlie_file",
				10,
			),
			dangling_requisite.New(
				"alpha",
				"alpha_service",
				"file",
				"/etc/delta*",
				11,
			),
			dangling_requisite.New(
				"alpha",
				"alpha_service",
				"file",
				"golf_hotel",
				12,
			),
			dangling_requisite.New("alpha", "alpha_service", "pkg", "kilo", 13),
		},
		r.NewDanglingRequisites,
	)
}

func TestCompareFlagsRequisiteOfRemovedName(t *testing.T) {
	r := command_tester.New(t).Rewrite(
		"requisite",
		"bravo.sls",
		`bravo_package:
  pkg.installed:
    - name: bravo-package

charlie_file:
  file.managed:
    - name: /etc/delta.conf

{% for name in ['hotel'] %}
golf_{{ name }}:
  file.directory:
    - name: /srv/{{ name }}
{% endfor %}

{% include 'oscar.sls' %}
`,
	)
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.NewDanglingStates)
	assert.Count(t, 0, r.NewUnreached)
	assert.Any(
		t,
		[]*dangling_requisite.Requisite{
			dangling_requisite.New("alpha", "alpha_service", "pkg", "kilo", 13),
		},
		r.NewDanglingRequisites,
	)
}

func TestCompareFlagsNewlyUnparsedState(t *testing.T) {
	r := command_tester.New(t).Rewrite(
		"dangling",
		"leftover.sls",
		"leftover_package:\n  pkg.installed: {{ november\n",
	)
	assert.False(t, r.Clean)
	assert.Count(t, 0, r.NewUnreached)
	assert.Any(
		t,
		[]*parse_failure.Failure{
			parse_failure.New("leftover", "line 3 column 1: {{ not closed"),
		},
		r.NewUnparsed,
	)
}

func TestCompareRefusesUnparsedReachedState(t *testing.T) {
	assert.String(
		t,
		"analysis incomplete, reached files do not parse in the tree after the change: lima (line 3 column 1: {{ not closed)\n",
		command_tester.New(t).RewriteRefusal(
			"requisite",
			"lima.sls",
			"lima_package:\n  pkg.installed: {{ november\n",
		),
	)
}

func TestCompareRefusesUnparsedTreeBefore(t *testing.T) {
	assert.String(
		t,
		"analysis incomplete, reached files do not parse in the tree before the change: bravo (line 4 column 4: tag with not supported, got \"with\")\n",
		command_tester.New(t).RewriteRefusal(
			"unparsed",
			"bravo.sls",
			"bravo_package:\n  pkg.installed\n",
		),
	)
}
