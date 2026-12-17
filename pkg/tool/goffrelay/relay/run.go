package relay

import (
	"context"
	"fmt"
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goffrelay/constant"
	"github.com/funtimecoding/soil/pkg/tool/goffrelay/relay/option"
	"log"
)

func Run(
	x context.Context,
	o *option.Relay,
	caller string,
) error {
	if caller != "" && caller != o.Extension {
		return fmt.Errorf("firefox relay: refused caller %s", caller)
	}

	x, cancel := context.WithCancel(x)
	defer cancel()
	c, _, e := websocket.Dial(x, join.Empty(constant.Scheme, o.Host), nil)

	if e != nil {
		return fmt.Errorf("firefox relay: dial %s: %w", o.Host, e)
	}

	defer func() { errors.LogOnError(c.CloseNow()) }()
	c.SetReadLimit(constant.FrameLimit)
	log.Printf("firefox relay: connected to %s", o.Host)
	closed := make(chan struct{}, 2)
	go forwardReply(x, c, closed)
	go forwardRequest(x, c, closed)
	<-closed

	return nil
}
