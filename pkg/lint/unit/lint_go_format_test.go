package unit

import (
	"github.com/funtimecoding/soil/pkg/lint"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/lint/constant"
	"github.com/funtimecoding/soil/pkg/lint/spacing"
	"github.com/funtimecoding/soil/pkg/lint/unit/lint_tester"
	"strings"
	"testing"
)

func TestGoFormatRealignsFieldsAfterBlankRemoved(t *testing.T) {
	spaced := spacing.Check(
		"alfa.go",
		strings.NewReader(
			"package alfa\n\ntype Bravo struct {\n\tCharlie string\n\tDelta   int\n\n\tEchoLongerName bool\n}\n",
		),
	)
	lint_tester.New(t).Report(
		"alfa.go",
		true,
		[]*concern.Concern{
			{
				Key:      constant.GoFormatKey,
				Text:     constant.GoFormatText,
				Path:     "alfa.go",
				Type:     constant.ConcernLine,
				Line:     4,
				LineText: "\tCharlie string",
				Fixed:    true,
			},
		},
		"package alfa\n\ntype Bravo struct {\n\tCharlie        string\n\tDelta          int\n\tEchoLongerName bool\n}\n",
		lint.GoFormat("alfa.go", strings.NewReader(spaced.Fixed)),
	)
}

func TestGoFormatLeavesFormattedFile(t *testing.T) {
	lint_tester.New(t).Report(
		"alfa.go",
		false,
		nil,
		"",
		lint.GoFormat(
			"alfa.go",
			strings.NewReader("package alfa\n\nvar Bravo = 1\n"),
		),
	)
}

func TestGoFormatLeavesUnparseableFile(t *testing.T) {
	lint_tester.New(t).Report(
		"alfa.go",
		false,
		nil,
		"",
		lint.GoFormat("alfa.go", strings.NewReader("package alfa\n\nfunc {\n")),
	)
}
