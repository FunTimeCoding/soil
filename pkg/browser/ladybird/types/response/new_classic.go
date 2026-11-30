package response

func NewClassic() *Classic {
	return &Classic{Value: NewClassicFailure()}
}
