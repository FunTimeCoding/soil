package overview

import (
	"context"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/common/model"
	"time"
)

func (s *Service) carried(
	x context.Context,
	instance string,
	query string,
	labels models.LabelSet,
	start time.Time,
	end time.Time,
) ([]*model.SampleStream, error) {
	r, e := s.metric.QueryWindow(
		x,
		instance,
		query,
		start,
		end,
		chartStep(start, end),
	)

	if e != nil {
		return nil, e
	}

	matrix, _ := r.Value.(model.Matrix)
	var result []*model.SampleStream

	for _, stream := range matrix {
		if carries(labels, stream.Metric) {
			result = append(result, stream)
		}
	}

	return result, nil
}
