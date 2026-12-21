package login_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (o *Tester) Login() (string, error) {
	o.t.Helper()
	names := make(chan string, 1)
	failures := make(chan error, 1)
	go func() {
		name, e := o.Client.Login(o.t.Context())
		names <- name
		failures <- e
	}()
	var opened string

	select {
	case opened = <-o.opened:
	case e := <-failures:
		return <-names, e
	}

	p := stall_client.New().Build()
	defer p.Close()
	r, e := p.ExchangeClient().Get(o.Gate.Browse(opened))
	assert.NoError(o.t, e)
	errors.PanicClose(r.Body)

	return <-names, <-failures
}
