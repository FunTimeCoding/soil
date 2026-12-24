package oversize_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/types/oversize"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/unit/store_tester"
)

func (o *Tester) Report(collection string) *oversize.Report {
	o.t.Helper()
	q := service_tester.New(o.t)
	q.Reranker.SetTokenLimit(o.tokenLimit)
	q.Counter.SetTokenLimit(o.embedTokenLimit)
	s := store_tester.New(o.t, store_tester.WithPath(q.Path))
	d := o.t.TempDir()
	s.WriteFixture(d, "alfa.md", "one two three\n")
	s.WriteFixture(
		d,
		"bravo.md",
		"one two\nthree four\nfive six\nseven eight nine ten\n",
	)
	s.WriteFixture(d, "charlie.md", "one two three four\nfive six seven\n")
	s.AddCollection("test", d, constant.DefaultGlob)
	s.Index("test")
	result, e := q.Service().Oversize(o.t.Context(), collection)
	assert.NoError(o.t, e)

	return result
}
