package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/domain/diff_report"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
)

func entryText(e *entry.Entry) *[]string {
	lines := diff_report.EntryText(e)

	if len(lines) == 0 {
		return nil
	}

	return &lines
}
