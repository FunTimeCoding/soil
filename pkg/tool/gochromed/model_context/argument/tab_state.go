package argument

type TabState struct {
	TabIdentifier string `json:"tab_id"`
	Title         string `json:"title"`
	Locator       string `json:"url"`
	IncludeLoaded bool   `json:"include_loaded"`
}
