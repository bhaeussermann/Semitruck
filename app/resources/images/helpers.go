package images

import (
	"bytes"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

func Load(imageData ImageData) (*ebiten.Image, error) {
	image, _, error := image.Decode(bytes.NewReader(imageData))
	if error != nil {
		return nil, error
	}
	return ebiten.NewImageFromImage(image), nil
}
