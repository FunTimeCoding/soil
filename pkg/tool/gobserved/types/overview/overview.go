package overview

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/alert"

type Overview struct {
	Alerts []*alert.Alert
	Down   []string
	Read   bool
}
