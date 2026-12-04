package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/unit/jinja_tester"
	"testing"
)

func TestLexerPlainTextDropsTrailingLineBreak(t *testing.T) {
	assert.Strings(
		t,
		[]string{"alpha_package:\n  pkg.installed:\n    - name: alpha"},
		jinja_tester.New(t).Texts("plain.sls", constant.TokenKindText),
	)
}

func TestLexerTrimMarkersStripWhitespace(t *testing.T) {
	jinja := jinja_tester.New(t)
	assert.Strings(
		t,
		[]string{"before", "inside\n", "after"},
		jinja.Texts("trim.sls", constant.TokenKindText),
	)
	assert.Strings(
		t,
		[]string{"{%-", "{%-"},
		jinja.Texts("trim.sls", constant.TokenKindBlockBegin),
	)
	assert.Strings(
		t,
		[]string{"-%}", "%}"},
		jinja.Texts("trim.sls", constant.TokenKindBlockEnd),
	)
}

func TestLexerTrimmedTextPositionedAtContent(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"before 1:1",
			"{%- 2:3",
			"if 2:7",
			"bravo 2:10",
			"-%} 2:16",
			"inside\n 3:3",
			"after 5:3",
			"{{- 5:9",
			"charlie 5:13",
			"}} 5:21",
			"{%- 6:1",
			"endif 6:5",
			"%} 6:11",
		},
		jinja_tester.New(t).Positions("trim.sls"),
	)
}

func TestLexerImplicitTuplePositions(t *testing.T) {
	jinja := jinja_tester.New(t)
	assert.Strings(
		t,
		[]string{
			"{% 1:1",
			"for 1:4",
			"d 1:8",
			"in 1:10",
			"alpha 1:13",
			", 1:20",
			"bravo 1:22",
			"%} 1:30",
			"{{ 1:32",
			"d 1:35",
			"}} 1:37",
			"{% 1:39",
			"endfor 1:42",
			"%} 1:49",
		},
		jinja.Positions("implicit-tuple.sls"),
	)
	assert.Strings(
		t,
		[]string{"alpha", "bravo"},
		jinja.Texts("implicit-tuple.sls", constant.TokenKindString),
	)
	assert.Strings(
		t,
		[]string{"for", "d", "in", "d", "endfor"},
		jinja.Texts("implicit-tuple.sls", constant.TokenKindName),
	)
}

func TestLexerStringEscapesDecoded(t *testing.T) {
	assert.Strings(
		t,
		[]string{"cmd.run", `bash -c "grep 'x' \. \d"`},
		jinja_tester.New(t).Texts("string-escape.sls", constant.TokenKindString),
	)
}

func TestLexerMultilineTagKeepsLines(t *testing.T) {
	assert.String(
		t,
		"delta 2:4",
		jinja_tester.New(t).Positions("multiline-tag.sls")[4],
	)
}

func TestLexerDictInsideVariable(t *testing.T) {
	jinja := jinja_tester.New(t)
	assert.Strings(
		t,
		[]string{"{", ":", ".", ",", ":", "{", ":", "}", "}"},
		jinja.Texts("dict-variable.sls", constant.TokenKindOperator),
	)
	assert.Strings(
		t,
		[]string{"1.5"},
		jinja.Texts("dict-variable.sls", constant.TokenKindFloat),
	)
	assert.Strings(
		t,
		[]string{"}}"},
		jinja.Texts("dict-variable.sls", constant.TokenKindVariableEnd),
	)
}

func TestLexerHeaderColonKept(t *testing.T) {
	assert.Strings(
		t,
		[]string{"!=", ":"},
		jinja_tester.New(t).Texts(
			"header-colon.sls",
			constant.TokenKindOperator,
		),
	)
}

func TestLexerBlockNotClosedFails(t *testing.T) {
	assert.String(
		t,
		"line 3 column 1: {% not closed",
		jinja_tester.New(t).Failure("block-not-closed.sls"),
	)
}

func TestLexerStringNotClosedFails(t *testing.T) {
	assert.String(
		t,
		"line 1 column 15: string not closed",
		jinja_tester.New(t).Failure("string-not-closed.sls"),
	)
}
