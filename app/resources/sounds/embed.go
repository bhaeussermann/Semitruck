package sounds

import (
	_ "embed"
)

type WaveData []byte

var (
	//go:embed bump.wav
	Bump_wav WaveData

	//go:embed beep.wav
	Beep_wav WaveData

	//go:embed cheer.wav
	Cheer_wav WaveData
)
