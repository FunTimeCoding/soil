package diff_report

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/module_range"
)

type Report struct {
	Entries        []*entry.Entry
	SourceUnparsed []string
	TargetUnparsed []string
	Modules        []*module_range.Range
}
