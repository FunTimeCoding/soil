//go:build windows

package windows_service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/windows_service/constant"
	"golang.org/x/sys/windows/svc"
)

func (h *Handler) Execute(
	_ []string,
	requests <-chan svc.ChangeRequest,
	changes chan<- svc.Status,
) (bool, uint32) {
	changes <- svc.Status{State: svc.StartPending}
	x, cancel := context.WithCancel(context.Background()) // goanalyze:ignore root_context
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.body(x)
	}()
	changes <- svc.Status{
		State:   svc.Running,
		Accepts: svc.AcceptStop | svc.AcceptShutdown,
	}

	for {
		select {
		case <-done:
			if x.Err() == nil {
				return true, constant.EndedUnasked
			}

			return false, 0
		case r := <-requests:
			switch r.Cmd {
			case svc.Interrogate:
				changes <- r.CurrentStatus
			case svc.Stop, svc.Shutdown:
				changes <- svc.Status{
					State:    svc.StopPending,
					WaitHint: uint32(constant.StopWait.Milliseconds()),
				}
				cancel()
			}
		}
	}
}
