package hypertext

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/funtimecoding/soil/pkg/errors"
)

func Markup(d *goquery.Document) string {
	result, e := d.Html()
	errors.PanicOnError(e)

	return result
}
