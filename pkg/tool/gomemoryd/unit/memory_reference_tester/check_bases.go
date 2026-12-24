package memory_reference_tester

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/domain/memory_reference"

func CheckBases(
	content string,
	bases ...string,
) []*memory_reference.Finding {
	return memory_reference.Check(content, bases, Resolver(), Known)
}
