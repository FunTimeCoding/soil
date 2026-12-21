package cleaner_tester

import "github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_tracker_tester"

func (o *Tester) Opened(
	context string,
	locator string,
) {
	o.Client.AddContext(context, locator)
	o.Tabs.Map.Observe(tab_tracker_tester.Load(context, locator))
}
