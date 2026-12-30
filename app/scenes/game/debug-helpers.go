package game

import (
	"github.com/bhaeussermann/semitruck/components"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DrawEdges(screen *ebiten.Image, vehicle vehicle, viewTopLeft components.Coordinatesf) {
	path := vector.Path{}
	for _, edgeLine := range getEdges(vehicle) {
		strokeLine := edgeLine.getStrokeLine()
		path.MoveTo(float32(strokeLine.x1 - viewTopLeft.X), float32(strokeLine.y1 - viewTopLeft.Y))
		path.LineTo(float32(strokeLine.x2 - viewTopLeft.X), float32(strokeLine.y2 - viewTopLeft.Y))
	}
	redColorScale := ebiten.ColorScale{}
	redColorScale.SetG(0)
	redColorScale.SetB(0)
	vector.StrokePath(
		screen,
		&path,
		&vector.StrokeOptions{Width: 1},
		&vector.DrawPathOptions{AntiAlias: false, ColorScale: redColorScale})
}
