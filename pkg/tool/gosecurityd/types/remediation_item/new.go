package remediation_item

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"

func New(
	subject remediation_subject.Subject,
	kind string,
	release string,
	source string,
) *Item {
	return &Item{
		Subject: subject,
		Kind:    kind,
		Release: release,
		Source:  source,
	}
}
