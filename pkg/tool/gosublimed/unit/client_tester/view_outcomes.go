package client_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/face"
	"github.com/funtimecoding/soil/pkg/tool/gosublimed/generated/client"
)

func ViewOutcomes(
	x context.Context,
	f face.Client,
) []string {
	var result []string
	record := func(
		v *client.View,
		e error,
	) {
		result = append(result, outcomeText(v, e))
	}
	record(f.GetView(x, 1))
	record(
		f.CreateView(
			x,
			client.CreateViewJSONRequestBody{
				Title:   "alfa",
				Content: "bravo charlie bravo",
				Syntax:  new("text"),
			},
		),
	)
	record(f.GetView(x, 1))
	record(
		f.EditView(
			x,
			1,
			client.EditViewJSONRequestBody{
				OldString: "bravo",
				NewString: "delta",
			},
		),
	)
	record(f.EditView(x, 1, client.EditViewJSONRequestBody{NewString: "delta"}))
	record(
		f.EditView(
			x,
			1,
			client.EditViewJSONRequestBody{
				OldString:  "bravo",
				NewString:  "delta",
				ReplaceAll: new(true),
			},
		),
	)
	record(
		f.EditView(
			x,
			9,
			client.EditViewJSONRequestBody{
				OldString: "bravo",
				NewString: "delta",
			},
		),
	)
	record(
		nil,
		f.SaveView(
			x,
			1,
			client.SaveViewJSONRequestBody{FilePath: new("/alfa/bravo.txt")},
		),
	)
	record(f.GetView(x, 1))
	record(nil, f.SaveView(x, 9, client.SaveViewJSONRequestBody{}))
	record(
		f.OpenFile(x, client.OpenFileJSONRequestBody{FilePath: "/charlie.txt"}),
	)
	views, e := f.GetViews(x)
	record(nil, e)

	for _, v := range views {
		record(&v, nil)
	}

	record(nil, f.CloseView(x, 1))
	record(f.GetView(x, 1))
	record(nil, f.CloseView(x, 1))
	views, e = f.GetViews(x)
	record(nil, e)

	for _, v := range views {
		record(&v, nil)
	}

	return result
}
