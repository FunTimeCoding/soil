package option

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"os"
	"time"
)

func NewMonitorEnvironment() *Monitor {
	if !environment.Exists("MONITORING_ENABLED") {
		return &Monitor{Enabled: false}
	}

	interval, e := time.ParseDuration(
		environment.Required("MONITORING_INTERVAL"),
	)
	errors.Panic(e)

	return &Monitor{
		Enabled:  true,
		Interval: interval,
		Channels: parseList(environment.Required("MONITORING_CHANNELS")),
		Topics:   parseList(environment.Required("MONITORING_TOPICS")),
		MessageLimit: integers.MustParse(
			environment.Required("MONITORING_MESSAGE_LIMIT"),
		),
		NotificationChannel: os.Getenv("MONITORING_NOTIFICATION_CHANNEL"),
		Username:            os.Getenv("MONITORING_USERNAME"),
	}
}
