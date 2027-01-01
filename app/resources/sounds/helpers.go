package sounds

import (
	"bytes"
	"io"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

func LoadWave(audioContext *audio.Context, soundData WaveData) (*audio.Player, error) {
	stream, error := wav.DecodeF32(bytes.NewReader(soundData))
	if error != nil {
		return nil, error
	}
	return newPlayerF32FromStream(stream, audioContext)
}

func LoadMp3(audioContext *audio.Context, soundData Mp3Data) (*audio.Player, error) {
	stream, error := mp3.DecodeF32(bytes.NewReader(soundData))
	if error != nil {
		return nil, error
	}
	return newPlayerF32FromStream(stream, audioContext)
}

func newPlayerF32FromStream(stream io.Reader, audioContext *audio.Context) (*audio.Player, error) {
	bytes, error := io.ReadAll(stream)
	if error != nil {
		return nil, error
	}
	return audioContext.NewPlayerF32FromBytes(bytes), nil
}
