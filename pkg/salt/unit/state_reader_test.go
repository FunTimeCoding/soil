package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/unit/jinja_tester"
	"testing"
)

func TestReaderIncludesCarryTheirConditions(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"include alpha.bravo line 2",
			"include foxtrot.golf line 5 [(pillar['charlie'] is defined)] [(grains['delta'] eq 'echo')]",
			"include .india line 7 [(pillar['charlie'] is defined)] [not (grains['delta'] eq 'echo') and (grains['delta'] eq 'hotel')]",
			"include juliet.{{}} line 9 [(pillar['charlie'] is defined)] [not (grains['delta'] eq 'echo') and not (grains['delta'] eq 'hotel')]",
			"include kilo.lima line 12",
			"include papa.quebec line 14 [(grains['os'] eq 'Debian')]",
			"include mike.november line 19 [(grains['os'] eq 'Debian')]",
		},
		jinja_tester.New(t).Edges("reader-includes.sls"),
	)
}

func TestReaderCompactLists(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"include alpha.compact line 2",
			"include bravo.compact line 3",
			"state charlie_package line 5",
			"requisite of charlie_package require pkg: delta line 9",
		},
		jinja_tester.New(t).Edges("reader-compact.sls"),
	)
}

func TestReaderStateEdges(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"state alpha_package line 1",
			"requisite of alpha_package require file: bravo_file line 5",
			"requisite of alpha_package require sls: charlie.delta line 6",
			"requisite of alpha_package require echo_service line 7",
			"requisite of alpha_package require cmd: run #1 line 8",
			"requisite of alpha_package watch in service: foxtrot line 10",
			"requisite of alpha_package require cmd: golf line 12",
			"state bravo_file line 14",
			"file of bravo_file bravo/hotel.conf line 16",
			"requisite of bravo_file onchanges pkg: alpha_package line 22",
			"state {{}}_directory line 25 [for ['india', 'juliet']]",
			"state orchestrate_lima line 34",
			"requisite of orchestrate_lima sls: mike.november line 37",
			"requisite of orchestrate_lima sls: oscar.papa line 38",
			"state quebec_package line 41 [(grains['os'] eq 'Debian')]",
		},
		jinja_tester.New(t).Edges("reader-state.sls"),
	)
}

func TestReaderIndentedDocument(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"include alpha.debian line 4 [(grains['os'] eq 'Debian')]",
			"state bravo_file line 6 [(grains['os'] eq 'Debian')]",
			"requisite of bravo_file require pkg: charlie line 10 [(grains['os'] eq 'Debian')]",
			"include alpha.other line 14 [not (grains['os'] eq 'Debian')]",
			`state echo "delta" || echo "echo" line 17`,
			"state foxtrot line 20",
		},
		jinja_tester.New(t).Edges("reader-indented.sls"),
	)
}

func TestReaderTemplateReferences(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"template alpha/map.jinja line 1",
			"template charlie/delta.yml line 2",
			"template foxtrot/{{}}.sls line 4 [(grains['os'] eq 'Debian')]",
			"file hotel/india.conf line 5 [(grains['os'] eq 'Debian')]",
		},
		jinja_tester.New(t).Edges("reader-templates.sls"),
	)
}
