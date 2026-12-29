package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
	"slices"
	"time"
)

func (s *Service) StaleRequests() []*request_entry.Entry {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	latest := time.Now().Add(-s.staleAge)
	var result []*request_entry.Entry

	for _, i := range s.inventory.Instances {
		for _, e := range s.open[i.Name] {
			if e.Request.Create != nil && !e.Request.Create.After(latest) {
				result = append(result, e)
			}
		}
	}

	slices.SortStableFunc(
		result,
		func(
			a *request_entry.Entry,
			b *request_entry.Entry,
		) int {
			return a.Request.Create.Compare(*b.Request.Create)
		},
	)

	return result
}
