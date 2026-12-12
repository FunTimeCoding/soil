package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/prometheus/types/message_meta"
	"time"
)

type LokiClient interface {
	QueryRange(
		query string,
		start time.Time,
		end time.Time,
		limit int,
	) ([]*message.Message, *message_meta.Meta, error)
	Query(query string) (*query_result.Result, error)
	Labels(
		start time.Time,
		end time.Time,
	) ([]string, error)
	LabelValues(
		start time.Time,
		end time.Time,
		label string,
	) ([]string, error)
	SeriesLabels(
		match string,
		start time.Time,
		end time.Time,
	) ([]map[string]string, error)
	Reachable(x context.Context) error
	Close()
}
