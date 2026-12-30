package remediation_concern

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_item"

func subjects(items []*remediation_item.Item) []string {
	result := make([]string, 0, len(items))

	for _, i := range items {
		result = append(result, string(i.Subject))
	}

	return result
}
