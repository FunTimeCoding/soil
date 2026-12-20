package remediation_builder

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"
)

type Builder struct {
	items       map[remediation_subject.Subject]*remediation_item.Item
	order       []*remediation_item.Item
	hosts       map[[2]string]bool
	found       map[[2]string]bool
	worst       map[[2]string]*system_result.Finding
	unimportant map[string]bool
}
