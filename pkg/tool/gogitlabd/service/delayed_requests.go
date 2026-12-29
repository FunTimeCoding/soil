package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"slices"
)

func (s *Service) delayedRequests() []*request_entry.Entry {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	var result []*request_entry.Entry

	for _, i := range s.inventory.Instances {
		for _, e := range s.open[i.Name] {
			if slices.Contains(e.Request.Raw.Labels, s.mergeLabel) {
				result = append(result, e)
			}
		}
	}

	return result
}
