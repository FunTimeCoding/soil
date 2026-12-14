package service_tester

import "github.com/funtimecoding/soil/pkg/web/option"

func (o *Tester) Web() *option.Web {
	return &o.option.Web
}
