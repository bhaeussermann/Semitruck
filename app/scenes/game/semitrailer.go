package game

import "math"

type semitrailer struct {
	spriteWidth, spriteLength float64
	width, length float64
	kingPinLocation float64
	wheelsLocation float64
	frontX, frontY float64
	direction float64
	bumpVelocityX, bumpVelocityY float64
	truck *truck
}

func (t *semitrailer) getDimensions() *dimensions {
	return &dimensions{t.width, t.length}
}

func (t *semitrailer) getLocation() *location {
	return &location{t.frontX, t.frontY, t.direction}
}

func (t *semitrailer) isCoupled() bool {
	return t.truck != nil
}

func (t *semitrailer) couple(truck *truck) {
	t.truck = truck
}

func (t *semitrailer) getVelocity() (float64, float64) {
	if !t.isCoupled() { return 0, 0 }

	directionDelta := math.Abs(t.direction - t.truck.direction)
	if directionDelta >= math.Pi * 2 { directionDelta -= math.Pi * 2 }
	kingPinToWheelAxleDistance := math.Abs(t.kingPinLocation - t.wheelsLocation) * t.spriteLength
	semitrailerSpeed := kingPinToWheelAxleDistance - math.Sqrt(sqr(kingPinToWheelAxleDistance) + sqr(t.truck.speed) - 2 * kingPinToWheelAxleDistance * t.truck.speed * math.Cos(directionDelta))

	return semitrailerSpeed * math.Cos(t.direction) + t.bumpVelocityX, semitrailerSpeed * math.Sin(t.direction) + t.bumpVelocityY
}

func (t *semitrailer) hasBumpVelocity() bool {
	return math.Abs(t.bumpVelocityX) + math.Abs(t.bumpVelocityY) > epsilon
}

func (t *semitrailer) setBumpVelocity(x, y float64) {
	t.bumpVelocityX = x
	t.bumpVelocityY = y
	t.truck.speed = 0
}

func (t *semitrailer) move(deltaX, deltaY float64) {
	t.frontX += deltaX
	t.frontY += deltaY
}

func (t *semitrailer) getKingPinLocation() (x float64, y float64) {
	return t.frontX - t.kingPinLocation * math.Cos(t.direction), t.frontY - t.kingPinLocation * math.Sin(t.direction)
}

func (t *semitrailer) pull(kingPinTargetX float64, kingPinTargetY float64) {
	wheelX, wheelY := t.frontX - t.wheelsLocation * math.Cos(t.direction), t.frontY - t.wheelsLocation * math.Sin(t.direction)
	t.direction = math.Atan2(kingPinTargetY - wheelY, kingPinTargetX - wheelX)
	t.frontX = kingPinTargetX + t.kingPinLocation * math.Cos(t.direction)
	t.frontY = kingPinTargetY + t.kingPinLocation * math.Sin(t.direction)
}

func (t *semitrailer) pullTruck() {
	truck := t.truck
	truckFrontWheelX, truckFrontWheelY := truck.getFrontWheelLocation()
	kingPinX, kingPinY := t.getKingPinLocation()
	truck.direction = math.Atan2(truckFrontWheelY - kingPinY, truckFrontWheelX - kingPinX)
	truck.frontX = kingPinX + truck.couplingPlateLocation * math.Cos(truck.direction)
	truck.frontY = kingPinY + truck.couplingPlateLocation * math.Sin(truck.direction)
}

func (t *semitrailer) moveFromBumpVelocity() {
	if !t.hasBumpVelocity() { return }

	kingPinX, kingPinY := t.getKingPinLocation()
	t.move(t.bumpVelocityX, t.bumpVelocityY)
	rearX := t.frontX - t.length * math.Cos(t.direction)
	rearY := t.frontY - t.length * math.Sin(t.direction)
	t.direction = math.Atan2(kingPinY - rearY, kingPinX - rearX)

	t.bumpVelocityX *= bumpVelocityDecay
	t.bumpVelocityY *= bumpVelocityDecay
}
