package file_download

import "net/http"

func New(locator string) *Download {
	return &Download{locator: locator, header: http.Header{}}
}
