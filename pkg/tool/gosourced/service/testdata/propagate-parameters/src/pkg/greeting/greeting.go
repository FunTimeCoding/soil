package greeting

func Greet() string {
	return "hello"
}

func Titled(title string) string {
	return title + Greet()
}
