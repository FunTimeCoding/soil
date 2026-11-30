package response

type ClassicFailure struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
