package game

import "math"

type semitrailer struct {
	spriteWidth, spriteLength float64
	width, length float64
	kingPinLocation float64
	wheelsLocation float64
	frontX, frontY float64
	direction float64
	isCoupled bool
}

func (t *semitrailer) getDimensions() *dimensions {
	return &dimensions{t.width, t.length}
}

func (t *semitrailer) getLocation() *location {
	return &location{t.frontX, t.frontY, t.direction}
}

func (t *semitrailer) getKingPinLocation() (x float64, y float64) {
	return t.frontX - t.kingPinLocation * math.Cos(t.direction), t.frontY - t.kingPinLocation * math.Sin(t.direction)
}

func (t *semitrailer) pull(kingPinTargetX float64, kingPinTargetY float64) {
	wheelAxleX, wheelAxleY := t.frontX - t.wheelsLocation * math.Cos(t.direction), t.frontY - t.wheelsLocation * math.Sin(t.direction)
	t.direction = math.Atan2(kingPinTargetY - wheelAxleY, kingPinTargetX - wheelAxleX)
	t.frontX = kingPinTargetX + t.kingPinLocation * math.Cos(t.direction)
	t.frontY = kingPinTargetY + t.kingPinLocation * math.Sin(t.direction)
}
