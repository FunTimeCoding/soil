package check_tester

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/client"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/face"
)

func (o *Tester) SourceDaemon() func() face.Client {
	return func() face.Client { return client.NewEnvironment() }
}
