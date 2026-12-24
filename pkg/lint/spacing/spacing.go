package spacing

import "github.com/funtimecoding/soil/pkg/lint/file_report"

type Spacing struct {
	report            *file_report.Report
	path              string
	previousLine      string
	previousBlank     bool
	pendingBraceBlank bool
	inBacktick        bool
	blockStack        []bool
	pendingControl    bool
	parenDepth        int
	pendingBlank      bool
	pendingBlankLine  int
}
