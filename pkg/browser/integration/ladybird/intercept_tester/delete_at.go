package intercept_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) DeleteAt(
	tab string,
	locator string,
) {
	o.t.Helper()
	assert.FatalOnError(o.t, o.Client.Navigate(tab, locator))
	assert.FatalOnError(o.t, o.Client.DeleteCookies(tab))
}
