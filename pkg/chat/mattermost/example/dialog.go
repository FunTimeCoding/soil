package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/tool/common"
	"github.com/funtimecoding/soil/pkg/web"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func Dialog(x context.Context) {
	w := http.NewServeMux()
	w.HandleFunc(webConstant.DialogPath, handleDialog)
	s := web.ListenAsynchronous(w)
	m := common.Mattermost()
	defer m.Close()

	if true {
		dialogPostButtons(x, m)
	}

	if false {
		dialogElements()
	}

	if false {
		dialogOpen(x, m)
	}

	if false {
		dialogSubmit(x, m)
	}

	console.Line("Cancel server with Ctrl-C")
	<-x.Done()
	console.Line("Shutdown server")
	web.GracefulShutdown(
		context.WithoutCancel(x),
		s,
		webConstant.ShutdownTimeout,
		false,
	)
}
