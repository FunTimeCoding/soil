package argument

type Download struct {
	TabIdentifier string `json:"tab_id"`
	Title         string `json:"title"`
	Locator       string `json:"url"`
	Name          string `json:"name"`
}
