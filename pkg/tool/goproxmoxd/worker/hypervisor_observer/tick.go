package hypervisor_observer

import "context"

func (o *Observer) tick(x context.Context) []error {
	samples := o.refresh(x)

	if x.Err() != nil {
		return nil
	}

	var result []error

	for _, v := range samples {
		if v.Failure == nil {
			continue
		}

		if o.quiet(v.Hypervisor, v.Failure) {
			continue
		}

		result = append(result, v.Failure)
	}

	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last = samples

	return result
}
