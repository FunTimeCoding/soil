package remediation_subject

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
)

func Host(
	kind string,
	name string,
) Subject {
	return Subject(join.Empty(kind, constant.SubjectSeparator, name))
}
