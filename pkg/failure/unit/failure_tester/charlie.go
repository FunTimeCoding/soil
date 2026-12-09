package failure_tester

import "context"

func (f *Tester) Charlie(x context.Context) error {
	return f.failure.Wait(x)
}
