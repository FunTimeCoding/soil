package cron

import "github.com/funtimecoding/soil/pkg/habitica/statistic"

type Cron struct {
	Ran      bool                 `json:"ran"`
	LastCron string               `json:"last_cron"`
	Old      *statistic.Statistic `json:"old,omitempty"`
	New      *statistic.Statistic `json:"new,omitempty"`
}
