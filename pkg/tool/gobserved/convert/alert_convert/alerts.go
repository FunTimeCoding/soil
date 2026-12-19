package alert_convert

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
)

func Alerts(v []*alert.Alert) []server.Alert {
	result := []server.Alert{}

	for _, a := range v {
		result = append(result, Alert(a))
	}

	return result
}
