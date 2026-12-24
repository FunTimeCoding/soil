package finding_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	findings, e := o.findings(x)

	if e != nil {
		return []error{e}
	}

	counts := map[string]float64{}

	for _, i := range findings {
		counts[i.Kind] += float64(i.Count)
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.counts = counts

	return nil
}
