package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/diff_report"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/symbol_revision"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/unit/revision_tester"
	"testing"
)

func TestReportTextKeepsSourceAsWritten(t *testing.T) {
	r := symbol_revision.New(
		map[string][]byte{
			"go.mod": []byte("module example.org/root\n"),
			"alfa.go": []byte(
				"package alfa\n\nconst Bravo = 1\n\nconst Charlie = Bravo\n\nfunc Delta() int {\n\t// echo\n\treturn Charlie\n}\n",
			),
		},
	)
	assert.String(
		t,
		"Charlie = Bravo",
		revision_tester.New(t).Symbol(r, ". alfa Charlie").Text,
	)
	assert.String(
		t,
		"func Delta() int {\n\t// echo\n\treturn Charlie\n}",
		revision_tester.New(t).Symbol(r, ". alfa Delta").Text,
	)
}

func TestReportTextShowsAddedWholeAndRemovedByItsFirstLine(t *testing.T) {
	r := diff_report.New(
		symbol_revision.New(
			map[string][]byte{
				"go.mod": []byte("module example.org/root\n"),
				"alfa.go": []byte(
					"package alfa\n\nfunc Echo() int {\n\treturn 1\n}\n",
				),
			},
		),
		symbol_revision.New(
			map[string][]byte{
				"go.mod": []byte("module example.org/root\n"),
				"alfa.go": []byte(
					"package alfa\n\nfunc Foxtrot() string {\n\treturn \"golf\"\n}\n",
				),
			},
		),
	)
	assert.Strings(
		t,
		[]string{"func Foxtrot() string {", "\treturn \"golf\"", "}"},
		diff_report.EntryText(r.Entries[0]),
	)
	assert.Strings(
		t,
		[]string{"func Echo() int {"},
		diff_report.EntryText(r.Entries[1]),
	)
}
