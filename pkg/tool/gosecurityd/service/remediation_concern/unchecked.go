package remediation_concern

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
)

func unchecked(d *system_result.Detail) bool {
	return d.Summary.Coverage != constant.CoverageUntracked &&
		!d.Summary.Checked
}
