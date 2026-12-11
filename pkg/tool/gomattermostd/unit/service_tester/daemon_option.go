package service_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/option"
	"time"
)

func (o *Tester) daemonOption() *option.Mattermost {
	result := option.New()
	result.LitePath = o.Path
	result.Mattermost = o.client

	if o.connector != nil {
		result.Connector = o.connector
	}

	if o.monitor {
		result.Monitor.Enabled = true
		result.Monitor.Interval = time.Hour
	}

	return result
}
