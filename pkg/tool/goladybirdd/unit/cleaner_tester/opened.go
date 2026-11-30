package cleaner_tester

import "github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_map_tester"

func (o *Tester) Opened(
	context string,
	locator string,
) {
	o.Client.AddContext(context, locator)
	o.Tabs.Map.Observe(tab_map_tester.Load(context, locator))
}
