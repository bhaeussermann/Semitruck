package images

import (
	_ "embed"
)

type ImageData []byte

var (
	//go:embed menu-background.jpg
	MenuBackground_jpg ImageData

	//go:embed pointer.png
	Pointer_png ImageData

	//go:embed road.png
	Road_png ImageData

	//go:embed truck.png
	Truck_png ImageData

	//go:embed semitrailer.png
	Semitrailer_png ImageData
)
