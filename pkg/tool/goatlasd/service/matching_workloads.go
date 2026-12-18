package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"

func (s *Service) MatchingWorkloads(
	place string,
	source string,
	packageName string,
) ([]*workload.Workload, error) {
	return s.store.MatchingWorkloads(place, source, packageName)
}
