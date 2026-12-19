package tunnel

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/ssh/constant"
	"github.com/funtimecoding/soil/pkg/ssh/types/tunnel_result"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"log"
	"net"
	"time"
)

func (t *Tunnel) Start(
	host string,
	targetHost string,
	targetPort int,
	localPort int,
) *tunnel_result.Result {
	if localPort == 0 {
		localPort = system.FindUnusedPort(webConstant.ListenPort)
	}

	go func() {
		parts := []string{
			constant.Command,
			constant.NoRemoteCommandArgument,
			constant.BackgroundArgument,
			constant.LocalPortForwardArgument,
			fmt.Sprintf("%d:%s:%d", localPort, targetHost, targetPort),
			host,
		}

		if t.Verbose {
			console.Format("Command: %s\n", parts)
		}

		r := run.New()

		if !t.NoOutput {
			r = r.WithStdio()
		}

		t.process = r.Open(context.Background(), parts...)

		for {
			d, dialFail := net.DialTimeout(
				systemConstant.Transmission,
				fmt.Sprintf("localhost:%d", localPort),
				time.Second*5,
			)

			if dialFail == nil {
				errors.LogClose(d)
				close(t.listening)

				break
			}

			time.Sleep(time.Second * 5)
		}

		close(t.started)

		if t.Verbose {
			console.Format(
				"Forward up: %s:%d to %s:%d\n",
				webConstant.Localhost,
				localPort,
				targetHost,
				targetPort,
			)
		}

		waitFail := t.process.Wait()

		if t.CleanStop && waitFail != nil {
			errors.PanicOnError(waitFail)

			if exit := t.process.ExitCode(); exit != 0 {
				log.Panicf(
					"non-zero exit code: %d\noutput: %s\n",
					exit,
					t.process.ProcessMessage(),
				)
			}
		}

		close(t.stopped)
	}()
	<-t.started
	<-t.listening

	return tunnel_result.New(localPort)
}
