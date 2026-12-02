package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/page_cursor"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"testing"
)

func TestPageCursorReadsCursorFromNextLocator(t *testing.T) {
	actual, e := page_cursor.Next(
		`<https://sentry.example/api/0/projects/alfa/bravo/issues/?&cursor=1420837590:0:1>; rel="previous"; results="false", <https://sentry.example/api/0/projects/alfa/bravo/issues/?&cursor=1420837533:0:0>; rel="next"; results="true"`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "1420837533:0:0", actual)
}

func TestPageCursorPrefersLocatorOverAttribute(t *testing.T) {
	actual, e := page_cursor.Next(
		`<https://sentry.example/api/0/issues/7/events/?&cursor=0:100:0>; rel="next"; results="true"; cursor="0:999:0"`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "0:100:0", actual)
}

func TestPageCursorEndsWhereNextHoldsNoResults(t *testing.T) {
	actual, e := page_cursor.Next(
		`<https://sentry.example/api/0/issues/7/events/?&cursor=0:0:1>; rel="previous"; results="true"; cursor="0:0:1", <https://sentry.example/api/0/issues/7/events/?&cursor=0:200:0>; rel="next"; results="false"; cursor="0:200:0"`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "", actual)
}

func TestPageCursorKeepsCommaInsideLocator(t *testing.T) {
	actual, e := page_cursor.Next(
		`<https://sentry.example/api/0/organizations/alfa/events/?field=id,title&cursor=0:100:0>; rel="next"; results="true"`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "0:100:0", actual)
}

func TestPageCursorReadsCursorBesideEncodedQuery(t *testing.T) {
	actual, e := page_cursor.Next(
		`<https://sentry.example/api/0/organizations/alfa/issues/?limit=2&query=is%3Aunresolved&statsPeriod=14d&cursor=1796168388000:0:1>; rel="previous"; results="false"; cursor="1796168388000:0:1", <https://sentry.example/api/0/organizations/alfa/issues/?limit=2&query=is%3Aunresolved&statsPeriod=14d&cursor=1796156274000:0:0>; rel="next"; results="true"; cursor="1796156274000:0:0"`,
	)
	assert.FatalOnError(t, e)
	assert.String(t, "1796156274000:0:0", actual)
}

func TestPageCursorRefusesMissingHeader(t *testing.T) {
	_, e := page_cursor.Next("")
	assert.True(t, unexpected.Is(e))
}

func TestPageCursorRefusesHeaderWithoutNext(t *testing.T) {
	_, e := page_cursor.Next(
		`<https://sentry.example/api/0/issues/7/events/?&cursor=0:0:1>; rel="previous"; results="false"`,
	)
	assert.True(t, unexpected.Is(e))
}

func TestPageCursorRefusesNextWithoutCursor(t *testing.T) {
	_, e := page_cursor.Next(
		`<https://sentry.example/api/0/issues/7/events/>; rel="next"; results="true"; cursor="0:100:0"`,
	)
	assert.True(t, unexpected.Is(e))
}
