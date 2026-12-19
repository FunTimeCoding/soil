package wdutil

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func collect(x context.Context) *Result {
	r := run.New()
	r.Start(x, "sudo", constant.Wdutil, constant.WdutilInformation)

	return &Result{Sequence: parseKey(r.OutputString, "Channel Sequence")}
}
