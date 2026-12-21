package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"path/filepath"
	"testing"
)

func TestServiceAtPathReadsWhatEarlierOneStored(t *testing.T) {
	p := filepath.Join(t.TempDir(), "corpus.db")
	assert.String(
		t,
		"",
		service_tester.New(t, service_tester.WithPath(p)).
			Service().
			MustPushDocument(
				t.Context(),
				"notes",
				"alfa.md",
				"# Alfa\n\nzulu.\n",
				nil,
			),
	)
	assert.Integer(
		t,
		1,
		service_tester.New(t, service_tester.WithPath(p)).
			Service().
			MustStatus().
			TotalDocuments,
	)
}
