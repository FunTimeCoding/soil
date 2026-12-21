package log_stream

import (
	"bufio"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

func (r *Reader) Follow(
	x context.Context,
	handle func(*event.Event) error,
) error {
	v := r.stream(
		x,
		constant.LogCommand,
		constant.LogStream,
		constant.LogStyleFlag,
		constant.LogStyle,
		constant.LogInformation,
		constant.LogPredicate,
		r.predicate,
	)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-x.Done():
			r.kill(v)
		case <-done:
		}
	}()
	var refused error
	s := bufio.NewScanner(v.Reader())
	s.Buffer(
		make([]byte, 0, constant.StreamLineBuffer),
		constant.StreamLineMaximum,
	)

	for s.Scan() {
		l := line(s.Bytes(), r.clock())

		if l == nil {
			continue
		}

		if e := handle(l); e != nil {
			refused = e
			r.kill(v)

			break
		}
	}

	f := v.Wait()

	if refused != nil {
		return refused
	}

	if x.Err() != nil {
		return nil
	}

	return f
}
