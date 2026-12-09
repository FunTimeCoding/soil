package argument

type CreateClient struct {
	Name            string `json:"name"`
	RedirectLocator string `json:"redirect_locator"`
	Audience        string `json:"audience"`
	Scope           string `json:"scope"`
	Public          bool   `json:"public"`
}
