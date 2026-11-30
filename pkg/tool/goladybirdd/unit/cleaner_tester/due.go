package cleaner_tester

import "time"

func (o *Tester) Due() {
	o.Tabs.Advance(15 * time.Second)
}
