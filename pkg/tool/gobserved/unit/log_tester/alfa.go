package log_tester

import "github.com/funtimecoding/soil/pkg/prometheus/loki/mock_client"

func (o *Tester) Alfa() *mock_client.Client {
	o.t.Helper()

	return o.Instance("alfa")
}
