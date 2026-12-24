package record

type Chunk struct {
	Sequence int
	Position int
	Vector   []float32
	Refusal  string
}
