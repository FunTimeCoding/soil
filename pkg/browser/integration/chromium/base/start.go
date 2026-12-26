package base

import (
	"context"
	"fmt"
	braveConstant "github.com/funtimecoding/soil/pkg/brave/constant"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func (s *Stack) Start(x context.Context) {
	s.T.Helper()
	s.process = run.New().Open(
		context.WithoutCancel(x),
		braveConstant.BravePath,
		"--headless=new",
		fmt.Sprintf("--remote-debugging-port=%d", s.Port),
		fmt.Sprintf("--user-data-dir=%s", s.profile),
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-gpu",
		constant.ChromiumNoCodeSignClone,
		constant.ChromiumFixtureStartPage,
	)
	waitReady(s.T, s.pool.ExchangeClient(), s.Port)
}
