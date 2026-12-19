package sounds

import (
	"bytes"
	"io"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
)

func Load(audioContext *audio.Context, soundData WaveData) (*audio.Player, error) {
	stream, error := wav.DecodeF32(bytes.NewReader(soundData))
	if error != nil {
		return nil, error
	}
	bytes, error := io.ReadAll(stream)
	if error != nil {
		return nil, error
	}
	player := audioContext.NewPlayerF32FromBytes(bytes)
	return player, nil
}
