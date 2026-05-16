package audio

type PCMInput struct {
	Samples    []float32
	SampleRate int
	DurationMS int64
}

type Decoder interface {
	Decode(path string) (PCMInput, error)
}
