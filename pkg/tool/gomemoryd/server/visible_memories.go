package server

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Server) visibleMemories(memories []memory_record.Memory) []memory_record.Memory {
	result := make([]memory_record.Memory, 0, len(memories))

	for _, m := range memories {
		if s.skipHidden(m.Tags) {
			continue
		}

		result = append(result, m)
	}

	return result
}
