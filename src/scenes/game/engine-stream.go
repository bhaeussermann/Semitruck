package game

import (
	"math"
	"math/rand/v2"
)

type engineStream struct {
	rpm float64
	currentOscillationLength float64
	previousBufferOscillationLength float64
	position int
}

func CreateEngineStream() *engineStream {
	return &engineStream {
		currentOscillationLength: math.MaxFloat64,
		previousBufferOscillationLength: math.MaxFloat64,
	}
}

func (s *engineStream) Close() error { 
	return nil
}

func (s *engineStream) SetRPM(rpm float64) {
	if s.rpm == rpm { return }
	s.rpm = rpm

	if s.rpm == 0 {
		s.currentOscillationLength = math.MaxFloat64
	} else {
		baseFrequency := s.rpm / 60 * cylinderCount / 2
		s.currentOscillationLength = sampleRate / baseFrequency
	}
}

func (s *engineStream) Read(buf []byte) (int, error) {
	if (s.currentOscillationLength != s.previousBufferOscillationLength) && (s.previousBufferOscillationLength != math.MaxFloat64) {
		// Match position to the updated oscillation length to avoid oscillation jumps causing distortion (crackling)
		s.position = int(float64(s.position) * s.currentOscillationLength / s.previousBufferOscillationLength)
	}
	
	currentBufferOscillationLength := s.currentOscillationLength
	for offset := 0; offset < sampleBufferSize; offset++ {
		sample := math.Float32bits(float32(getSample(s.position + offset, currentBufferOscillationLength)))
		buf[offset * 8] = byte(sample)
		buf[offset * 8 + 1] = byte(sample >> 8)
		buf[offset * 8 + 2] = byte(sample >> 16)
		buf[offset * 8 + 3] = byte(sample >> 24)
		buf[offset * 8 + 4] = byte(sample)
		buf[offset * 8 + 5] = byte(sample >> 8)
		buf[offset * 8 + 6] = byte(sample >> 16)
		buf[offset * 8 + 7] = byte(sample >> 24)
	}
	s.position += sampleBufferSize
	s.previousBufferOscillationLength = currentBufferOscillationLength

	return sampleBufferSize * bytesPerSample, nil
}

func getSample(sample int, oscillationLength float64) float64 {
	phase := 2 * math.Pi * float64(sample) / oscillationLength + sampleJitter[sample % len(sampleJitter)]

	var harmonicStack float64 = 0
	for level := 1; level <= harmonicCount; level++ {
		harmonicStack += math.Sin(phase * float64(level)) * decayFactors[level - 1]
	}

	// Soft distortion
	harmonicStack = math.Tanh(1.8 * harmonicStack)

	return harmonicStack
}

var sampleJitter []float64
var decayFactors []float64

func init() {
	sampleJitter = getSampleJitter()

	decayFactors = make([]float64, harmonicCount)
	for level := 1; level <= harmonicCount; level++ {
		decayFactors[level - 1] = 1 / math.Pow(float64(level), 1.5)
	}
}

func getSampleJitter() []float64 {
	const (
		jitterSampleCount = 3000
		smoothingWindow = 1500
		jitterAmplification = 2.0
	)

	noise := make([]float64, jitterSampleCount)
	for index := 0; index < jitterSampleCount; index++ {
		noise[index] = jitterAmplification * rand.NormFloat64()
	}
	return smooth(noise, smoothingWindow)
}

func smooth(numbers []float64, n int) []float64 {
	windowSum := 0.0
	leftWingLength := n / 2 - (n + 1) % 2
	rightWingLength := n / 2
	for index := len(numbers) - leftWingLength - 1; index < len(numbers); index++ {
		windowSum += numbers[index]
	}
	for index := 0; index < rightWingLength; index++ {
		windowSum += numbers[index]
	}

	result := make([]float64, len(numbers))
	for index := range result {
		windowSum += numbers[(index + rightWingLength) % len(result)]
		leftIndex := index - leftWingLength - 1
		if leftIndex < 0 { leftIndex += len(result) }
		windowSum -= numbers[leftIndex]

		result[index] = windowSum / float64(n)
	}
	return result
}

const (
	bytesPerSample = 8
	sampleRate = 44000
	sampleBufferSize = 4000
	cylinderCount = 6
	harmonicCount = 13
)
