package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/label_result"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/result/generic/float"
	"github.com/funtimecoding/soil/pkg/prometheus/result/generic/integer"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/funtimecoding/soil/pkg/prometheus/types/selector"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"time"
)

type PrometheusClient interface {
	Address() string
	AllLabels(x context.Context) ([]string, error)
	AllMetrics(x context.Context) ([]string, error)
	Close()
	GraphLink(expression string) string
	IntegerExists(
		x context.Context,
		q string,
		t time.Time,
	) (bool, error)
	LabelNames(
		x context.Context,
		matches []string,
		start time.Time,
		end time.Time,
	) (*label_result.Result, error)
	LabelValues(
		x context.Context,
		label string,
		matches []string,
		start time.Time,
		end time.Time,
	) (*label_result.Result, error)
	Metadata(x context.Context, metric string) (map[string][]v1.Metadata, error)
	MustAllLabels(x context.Context) []string
	MustAllMetrics(x context.Context) []string
	MustLabelNames(
		x context.Context,
		matches []string,
		start time.Time,
		end time.Time,
	) *label_result.Result
	MustMetadata(x context.Context, metric string) map[string][]v1.Metadata
	MustQuery(
		x context.Context,
		q string,
		t time.Time,
	) *query_result.Result
	MustQueryFloat(
		x context.Context,
		q string,
		t time.Time,
	) float64
	MustQueryIntegers(
		x context.Context,
		q string,
		t time.Time,
	) map[string]int
	MustQueryRange(
		x context.Context,
		q string,
		r v1.Range,
	) *query_result.Result
	MustQueryVector(x context.Context, q string) float64
	MustRules(x context.Context) *rule_list.List
	MustSeries(x context.Context) v1.TSDBResult
	MustStatus(x context.Context) v1.RuntimeinfoResult
	MustTargets(x context.Context) v1.TargetsResult
	Query(
		x context.Context,
		q string,
		t time.Time,
	) (*query_result.Result, error)
	QueryExemplar(
		x context.Context,
		q string,
		start time.Time,
		end time.Time,
	) ([]v1.ExemplarQueryResult, error)
	QueryFloat(
		x context.Context,
		q string,
		t time.Time,
	) (float64, error)
	QueryFloats(
		x context.Context,
		q string,
		t time.Time,
	) (map[string]float64, error)
	QueryInteger(
		x context.Context,
		q string,
		t time.Time,
	) (int, error)
	QueryIntegers(
		x context.Context,
		q string,
		t time.Time,
	) (map[string]int, error)
	QueryRange(
		x context.Context,
		q string,
		r v1.Range,
	) (*query_result.Result, error)
	QueryStructFloat(
		x context.Context,
		q string,
		fallback float64,
		t time.Time,
	) (*float.Result, error)
	QueryStructInteger(
		x context.Context,
		q string,
		fallback int,
		t time.Time,
	) (*integer.Result, error)
	QueryVector(x context.Context, q string) (float64, error)
	Reachable(x context.Context) error
	Rules(x context.Context) (*rule_list.List, error)
	Selectors(
		x context.Context,
		query string,
	) ([]*selector.Selector, error)
	Series(x context.Context) (v1.TSDBResult, error)
	Status(x context.Context) (v1.RuntimeinfoResult, error)
	Targets(x context.Context) (v1.TargetsResult, error)
	TargetsMetadata(x context.Context) ([]v1.MetricMetadata, error)
}
