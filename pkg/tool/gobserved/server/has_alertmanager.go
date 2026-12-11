package server

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance"

func hasAlertmanager(i *instance.Instance) bool {
	return i.Alertmanager != nil
}
