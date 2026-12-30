package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gokubernetesd/service"

func (t *Tester) RestartService() *service.Service {
	t.t.Helper()
	t.service = nil

	return t.Service()
}
