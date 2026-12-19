package cancelling_transport

import "context"

func New(
	status int,
	cancel context.CancelFunc,
) *Transport {
	return &Transport{status: status, cancel: cancel}
}
