package request

func NewPosition(
	x int,
	y int,
	width int,
	height int,
) *Position {
	return &Position{X: x, Y: y, Width: width, Height: height}
}
