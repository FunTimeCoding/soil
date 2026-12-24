package gocheck

import "github.com/funtimecoding/soil/pkg/lint/inspection_export/finding"

func inspectionOnly(
	findings []*finding.Finding,
	inspection string,
) []*finding.Finding {
	result := []*finding.Finding{}

	for _, f := range findings {
		if f.Inspection == inspection {
			result = append(result, f)
		}
	}

	return result
}
