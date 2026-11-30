package cleaner_tester

import "github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/tab_map_tester"

func (o *Tester) Closed(
	context string,
	locators ...string,
) {
	for _, v := range locators {
		o.Tabs.Map.Observe(tab_map_tester.Load(context, v))
	}

	o.Tabs.Map.Observe(tab_map_tester.Destroyed(context))
}
