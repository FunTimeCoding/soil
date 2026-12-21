package service

import "github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/memory_record"

func (s *Service) ListFullMemories(
	tag string,
	scope string,
) ([]memory_record.Memory, error) {
	summaries, e := s.store.ListMemories("", tag, scope, true)

	if e != nil {
		return nil, e
	}

	var result []memory_record.Memory

	for _, sum := range summaries {
		m, e := s.store.GetMemory(sum.Identifier)

		if e != nil {
			continue
		}

		result = append(result, *m)
	}

	return result, nil
}
