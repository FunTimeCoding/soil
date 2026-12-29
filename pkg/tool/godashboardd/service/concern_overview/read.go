package concern_overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/concern_board"
	"github.com/prometheus/common/model"
	"slices"
)

func (s *Service) read(x context.Context) (*concern_board.Board, error) {
	concerns, e := s.samples(x, constant.ConcernQuery)

	if e != nil {
		return nil, e
	}

	unchecked, f := s.samples(x, constant.UncheckedQuery)

	if f != nil {
		return nil, f
	}

	missing, g := s.samples(x, constant.MissingQuery)

	if g != nil {
		return nil, g
	}

	result := concern_board.New()
	result.Read = true
	asked := map[model.LabelValue][]*model.Sample{}

	for _, v := range slices.Concat(concerns, unchecked) {
		address := v.Metric[constant.InstanceLabel]
		asked[address] = append(asked[address], v)
	}

	for address, samples := range asked {
		s.ask(x, result, string(address), samples)
	}

	for _, v := range missing {
		result.Card(
			string(v.Metric[constant.JobLabel]),
			"",
		).Reason = constant.MissingReason
	}

	result.Sort()

	return result, nil
}
