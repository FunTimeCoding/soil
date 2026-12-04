package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/unit/jinja_tester"
	"testing"
)

func TestParserStatementsOutline(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"from 'alpha/map.jinja' import bravo, charlie as delta context=true",
			`text "\n"`,
			"import 'echo/macros.jinja' as foxtrot context=false",
			`text "\n"`,
			"import_yaml 'golf/hotel.yml' as india",
			`text "\n"`,
			"include 'juliet/kilo.sls' missing=true context=false",
			`text "\n"`,
			"include 'lima/mike.sls' missing=false context=true",
			`text "\n"`,
			"set (lima, mike,) = (november, oscar,)",
			`text "\n"`,
			"do papa.update({'quebec': 1})",
			`text "\n"`,
			"macro romeo(sierra, tango) defaults ('uniform')",
			"  print (sierra ~ tango)",
			`text "\n"`,
			"if (victor eq 'whiskey')",
			`  text "\nxray: "`,
			"  print yankee",
			`  text "\n"`,
			"elif zulu",
			`  text "\nalpha: 1\n"`,
			"elif (bravo is defined)",
			`  text "\n"`,
			"else",
			`  text "\ncharlie: "`,
			"  print (delta | default('echo'))",
			`  text "\n"`,
			`text "\n"`,
			"for (foxtrot, golf,) in hotel.items() if golf",
			`  text "\n- "`,
			"  print foxtrot",
			`  text "\n"`,
			"else",
			`  text "\n- india\n"`,
		},
		jinja_tester.New(t).Outline("statements.sls"),
	)
}

func TestParserTextAndPrintsGroupedIntoOutputs(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"from",
			"output",
			"import",
			"output",
			"salt import",
			"output",
			"include",
			"output",
			"include",
			"output",
			"set",
			"output",
			"do",
			"output",
			"macro",
			"output",
			"if",
			"output",
			"for",
		},
		jinja_tester.New(t).TopKinds("statements.sls"),
	)
	assert.Strings(
		t,
		[]string{"output"},
		jinja_tester.New(t).TopKinds("expressions.sls"),
	)
}

func TestParserStatementNotClosedFails(t *testing.T) {
	assert.String(
		t,
		"end of template: expected elif or else or endif",
		jinja_tester.New(t).ParseFailure("statement-not-closed.sls"),
	)
}

func TestParserUnsupportedTagFails(t *testing.T) {
	assert.String(
		t,
		`line 1 column 4: tag with not supported, got "with"`,
		jinja_tester.New(t).ParseFailure("statement-unsupported.sls"),
	)
}

func TestParserConstantLoopTargetFails(t *testing.T) {
	assert.String(
		t,
		`line 1 column 8: cannot assign to this target, got "alpha"`,
		jinja_tester.New(t).ParseFailure("statement-bad-target.sls"),
	)
}

func TestParserStrayEndTagFails(t *testing.T) {
	assert.String(
		t,
		`line 2 column 4: unknown tag, got "endif"`,
		jinja_tester.New(t).ParseFailure("statement-stray-end.sls"),
	)
}
