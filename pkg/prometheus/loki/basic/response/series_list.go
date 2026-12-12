package response

type SeriesList struct {
	Status string              `json:"status"`
	Sets   []map[string]string `json:"data"`
}
