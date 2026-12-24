package memory_reference_tester

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"

func Check(content string) []*memory_reference.Finding {
	return CheckBases(content)
}
