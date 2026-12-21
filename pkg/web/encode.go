package web

import (
	"encoding/json/v2"
	"net/http"
)

func Encode(
	w http.ResponseWriter,
	a any,
) {
	PanicWriteError(json.MarshalWrite(w, a, json.Deterministic(true)))
}
