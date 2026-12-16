package intercept_tester

import "github.com/funtimecoding/soil/pkg/assert"

func (o *Tester) DeleteSiteCookies(
	tab string,
	locator string,
) {
	o.t.Helper()
	assert.FatalOnError(o.t, o.Client.Navigate(o.t.Context(), tab, locator))
	assert.FatalOnError(o.t, o.Client.DeleteCookies(o.t.Context(), tab))
}
