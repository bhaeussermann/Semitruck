package game

import (
	"math"
	"slices"

	"github.com/bhaeussermann/semitruck/components"
)

type semitrailerDestination struct {
	topLeft components.Coordinatesf
	width, length float64
	direction float64
	edgeLines []*edgeLine
}

func createSemitrailerDestination(topLeftX, topLeftY, width, length, direction float64) *semitrailerDestination {
	lengthOffsetX := length * math.Cos(direction)
	lengthOffsetY := length * math.Sin(direction)
	widthOffsetX := -width * math.Sin(direction)
	widthOffsetY := width * math.Cos(direction)

	return &semitrailerDestination{
		topLeft: components.Coordinatesf{X: topLeftX, Y: topLeftY},
		width: width,
		length: length,
		direction: direction,
		edgeLines: []*edgeLine{
			createEdgeLine(topLeftX, topLeftY, topLeftX + lengthOffsetX, topLeftY + lengthOffsetY, direction + math.Pi / 2),
			createEdgeLine(topLeftX + lengthOffsetX, topLeftY + lengthOffsetY, topLeftX + lengthOffsetX + widthOffsetX, topLeftY + lengthOffsetY + widthOffsetY, direction + math.Pi),
			createEdgeLine(topLeftX, topLeftY, topLeftX + widthOffsetX, topLeftY + widthOffsetY, direction),
			createEdgeLine(topLeftX + widthOffsetX, topLeftY + widthOffsetY, topLeftX + lengthOffsetX + widthOffsetX, topLeftY + lengthOffsetY + widthOffsetY, direction - math.Pi / 2),
		},
	}
}

func (d *semitrailerDestination) containsPoint(x, y float64) bool {
	return !slices.ContainsFunc(d.edgeLines, func(e *edgeLine) bool { return !e.isInFront(x, y) })
}
