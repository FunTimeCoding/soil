package recovery

import "context"

func (r *Recovery) RunContext(
	x context.Context,
	f func(),
) {
	defer func() {
		v := recover()

		if v == nil {
			return
		}

		if x.Err() != nil {
			r.logger.Plain("panic after cancellation: %v", v)

			return
		}

		r.reporter.Recover(v)
		r.logger.Plain("recovered from panic: %v", v)
	}()
	f()
}
