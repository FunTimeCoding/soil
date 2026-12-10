package watch

import "context"

func (w *Watch) Poll(x context.Context) {
	s, e := w.status(x)

	if e != nil {
		w.reachable.Set(0)

		return
	}

	w.reachable.Set(1)

	if s.Sealed {
		w.sealed.Set(1)
	} else {
		w.sealed.Set(0)
	}
}
