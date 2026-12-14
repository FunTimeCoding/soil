package overview

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/comparison"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/alert_chart"
	"github.com/prometheus/alertmanager/api/v2/models"
	"time"
)

func (s *Service) chart(
	x context.Context,
	instance string,
	c *comparison.Comparison,
	labels models.LabelSet,
	start time.Time,
	end time.Time,
) (*alert_chart.Chart, error) {
	result := alert_chart.New(c, start, end)
	left, e := s.carried(x, instance, c.Left, labels, start, end)

	if e != nil {
		return nil, e
	}

	result.Left = left

	if c.Constant {
		return result, nil
	}

	right, f := s.carried(x, instance, c.Right, labels, start, end)

	if f != nil {
		return nil, f
	}

	result.Right = right

	return result, nil
}
