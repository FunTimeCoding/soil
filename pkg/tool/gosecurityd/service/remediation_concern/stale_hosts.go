package remediation_concern

import "github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/system_result"

func staleHosts(details []*system_result.Detail) map[string]bool {
	result := map[string]bool{}

	for _, d := range details {
		if d.Summary.Stale {
			result[d.Summary.Name] = true
		}
	}

	return result
}
