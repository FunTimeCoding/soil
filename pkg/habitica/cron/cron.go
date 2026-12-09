package cron

import "github.com/funtimecoding/soil/pkg/habitica/statistic"

type Cron struct {
	RolledOver bool                 `json:"rolled_over"`
	LastCron   string               `json:"last_cron"`
	Old        *statistic.Statistic `json:"old,omitempty"`
	New        *statistic.Statistic `json:"new,omitempty"`
}
