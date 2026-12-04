package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/unit/jinja_tester"
	"testing"
)

func TestParserExpressionsFollowJinjaPrecedence(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"((grains['os'] eq 'Debian') and not(alpha.bravo))",
			"(charlie or (delta and echo))",
			"(('foxtrot' in golf) or (hotel notin ['india', 'juliet']))",
			"((kilo | default('lima', true)) | float)",
			"((mike is defined) and not((november is none)))",
			"(oscar is sameas(papa))",
			"salt['pillar.get']('quebec:romeo', default=[], *sierra)",
			"(tango[1:2:] ~ uniform[::2] ~ victor[::])",
			"(whiskey if xray else yankee)",
			"{'zulu': (1, 2.5,), 'alpha': (,)}",
			"('bravocharlie' ~ true ~ none ~ -(3))",
			"((delta[0] + (((echo * 2) // 3) % 4)) - (foxtrot ** 2))",
			"(golf, hotel,)",
			"[(india if juliet else kilo)]",
		},
		jinja_tester.New(t).Outputs("expressions.sls"),
	)
}

func TestParserIncompleteExpressionFails(t *testing.T) {
	assert.String(
		t,
		`line 1 column 19: unexpected token, got "}}"`,
		jinja_tester.New(t).ParseFailure("expression-incomplete.sls"),
	)
}

func TestParserChainedTestFails(t *testing.T) {
	assert.String(
		t,
		`line 1 column 19: tests cannot be chained with is, got "is"`,
		jinja_tester.New(t).ParseFailure("expression-chained-test.sls"),
	)
}
