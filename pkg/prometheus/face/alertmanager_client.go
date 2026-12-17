package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/advanced_option"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert/statistic"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert_filter"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/silence"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
	"github.com/prometheus/alertmanager/api/v2/models"
	"github.com/prometheus/alertmanager/pkg/labels"
	"time"
)

type AlertmanagerClient interface {
	Address() string
	Alerts(
		x context.Context,
		p *advanced_option.Alert,
		f *alert_filter.Filter,
		r *rule_list.List,
	) ([]*alert.Alert, *statistic.Statistic, error)
	Close()
	Create(
		x context.Context,
		name string,
		instance string,
		summary string,
		description string,
		generator string,
	) error
	DeleteSilence(x context.Context, identifier string) error
	Groups(x context.Context) (models.AlertGroups, error)
	MustAlerts(
		x context.Context,
		p *advanced_option.Alert,
		f *alert_filter.Filter,
		r *rule_list.List,
	) ([]*alert.Alert, *statistic.Statistic)
	MustCreate(
		x context.Context,
		name string,
		instance string,
		summary string,
		description string,
		generator string,
	)
	MustDeleteSilence(x context.Context, identifier string)
	MustSilences(x context.Context, expired bool) []*silence.Silence
	MustSimpleSilence(
		x context.Context,
		alert string,
		r *rule_list.List,
	) string
	MustStatus(x context.Context) *models.AlertmanagerStatus
	PostSilence(
		x context.Context,
		identifier string,
		alert string,
		comment string,
		start time.Time,
		end time.Time,
	) (string, error)
	Reachable(x context.Context) error
	Receivers(x context.Context) ([]*models.Receiver, error)
	SetSilence(
		x context.Context,
		alert string,
		comment string,
		d time.Duration,
		r *rule_list.List,
	) (string, error)
	SetMatcherSilence(
		x context.Context,
		alert string,
		narrow labels.Matchers,
		author string,
		comment string,
		d time.Duration,
		r *rule_list.List,
	) (string, error)
	RuleSilence(x context.Context, name string) (*silence.Silence, error)
	SilenceExists(x context.Context, name string) (bool, error)
	Silences(x context.Context, expired bool) ([]*silence.Silence, error)
	SimpleSilence(
		x context.Context,
		alert string,
		r *rule_list.List,
	) (string, error)
	Status(x context.Context) (*models.AlertmanagerStatus, error)
}
