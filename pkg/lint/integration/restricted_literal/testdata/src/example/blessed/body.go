package blessed

import "example/fakehttp"

func Body() *fakehttp.Body {
	return &fakehttp.Body{Error: "allowed"}
}
