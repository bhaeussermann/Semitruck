package sounds

import (
	_ "embed"
)

type WaveData []byte
type Mp3Data []byte

var (
	//go:embed bump.wav
	Bump_wav WaveData

	//go:embed beep.wav
	Beep_wav WaveData

	//go:embed cheer.mp3
	Cheer_mp3 Mp3Data

	//go:embed hoh.wav
	Hoh_wav WaveData
)
