package service_tester

import "time"

func (o *Tester) Now() time.Time {
	o.moment = o.moment.Add(time.Minute)

	return o.moment
}
