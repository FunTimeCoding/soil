package measure

import (
	"github.com/funtimecoding/soil/pkg/console/table"
	"github.com/funtimecoding/soil/pkg/integers"
	"github.com/funtimecoding/soil/pkg/measure/constant"
	"github.com/funtimecoding/soil/pkg/measure/file"
	"github.com/funtimecoding/soil/pkg/measure/result"
	"slices"
)

func printFiles(r *result.Result) {
	t := table.New(
		constant.ColumnLanguage,
		constant.ColumnBlank,
		constant.ColumnComment,
		constant.ColumnCode,
		constant.ColumnPath,
	).Right(1, 2, 3)
	files := slices.Clone(r.Files)
	slices.SortStableFunc(files, file.ComparePath)

	for _, f := range files {
		t.Add(
			f.Language,
			integers.Format(f.Count.Blank),
			integers.Format(f.Count.Comment),
			integers.Format(f.Count.Code),
			f.Path,
		)
	}

	t.Print()
}
