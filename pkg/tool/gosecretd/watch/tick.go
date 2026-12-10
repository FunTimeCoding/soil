package watch

import "context"

func (w *Watch) tick(x context.Context) []error {
	w.Poll(x)

	return nil
}
