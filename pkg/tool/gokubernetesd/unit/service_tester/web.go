package service_tester

import "github.com/funtimecoding/soil/pkg/web/option"

func (t *Tester) Web() *option.Web {
	return &t.option.Web
}
