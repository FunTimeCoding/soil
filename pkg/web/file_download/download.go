package file_download

import "net/http"

type Download struct {
	locator string
	header  http.Header
}
