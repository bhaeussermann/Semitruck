package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type truck struct {
	spriteWidth, spriteLength float64
	width, length float64
	wheelDistance float64
	couplingPlateLocation float64
	frontX, frontY float64
	direction float64
	wheelTurnDirection float64
	speed float64
	reversingCountDown int
	bumpVelocityX, bumpVelocityY float64
}

func (t *truck) getDimensions() *dimensions {
	return &dimensions{t.width, t.length}
}

func (t *truck) getLocation() *location {
	return &location{t.frontX, t.frontY, t.direction}
}

func (t *truck) getCouplingPlateLocation() (x float64, y float64) {
	return t.frontX - t.couplingPlateLocation * math.Cos(t.direction), t.frontY - t.couplingPlateLocation * math.Sin(t.direction)
}

func (t *truck) getEngineRPM() float64 {
	return idleRpm + ((maximumRpm - idleRpm) * t.getEffectiveSpeed() / maximumStraightForwardSpeed)
}

func (t *truck) isReversing() bool {
	return t.reversingCountDown > 0
}

func (t *truck) getEffectiveSpeed() float64 {
	propelVelocityX, propelVelocityY := t.speed * math.Cos(t.direction), t.speed * math.Sin(t.direction)
	return math.Sqrt(sqr(propelVelocityX + t.bumpVelocityX) + sqr(propelVelocityY + t.bumpVelocityY))
}

func (t *truck) updateMovement() {
	t.updateSpeed()
	t.turn()
	t.moveFromBumpVelocity()
	t.propel()
}

func (t *truck) updateSpeed() {
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		turningFactor := math.Abs(t.wheelTurnDirection) / maximumTurnAngle
		maximumSpeed := maximumStraightForwardSpeed * (1 - turningFactor) + maximumTurningForwardSpeed * turningFactor
		t.speed = math.Min(maximumSpeed, t.speed + acceleration)
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		if t.speed >= acceleration {
			t.speed *= breakFactor
		} else {
			t.speed = math.Max(-maximumReverseSpeed, t.speed - acceleration)
		}
	} else {
		t.speed *= frictionFactor
		if math.Abs(t.speed) < epsilon {
			t.speed = 0
		}
	}

	if t.speed < -reversingSpeedThreshold {
		t.reversingCountDown = reversingCountDownStart
	} else if t.reversingCountDown > 0 {
		t.reversingCountDown--
	}

	t.bumpVelocityX *= bumpFrictionFactor
	t.bumpVelocityY *= bumpFrictionFactor
}

func (t *truck) turn() {
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		t.wheelTurnDirection = math.Max(-maximumTurnAngle, t.wheelTurnDirection - turnSpeed)
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		t.wheelTurnDirection = math.Min(maximumTurnAngle, t.wheelTurnDirection + turnSpeed)
	} else if math.Abs(t.wheelTurnDirection) < turnSpeed {
		t.wheelTurnDirection = 0
	} else if t.wheelTurnDirection > 0 {
		t.wheelTurnDirection -= turnSpeed
	} else {
		t.wheelTurnDirection += turnSpeed
	}
}

func (t *truck) moveFromBumpVelocity() {
	if math.Abs(t.bumpVelocityX) + math.Abs(t.bumpVelocityY) <= epsilon {
		return
	}

	rearWheelX := t.frontX - t.length * rearWheelLengthRatio * math.Cos(t.direction)
	rearWheelY := t.frontY - t.length * rearWheelLengthRatio * math.Sin(t.direction)

	t.frontX += t.bumpVelocityX
	t.frontY += t.bumpVelocityY
	t.direction = math.Atan2(t.frontY - rearWheelY, t.frontX - rearWheelX)
}

func (t *truck) propel() {
	if math.Abs(t.speed) <= epsilon {
		return
	}

	rearWheelX := t.frontX - t.length * rearWheelLengthRatio * math.Cos(t.direction)
	rearWheelY := t.frontY - t.length * rearWheelLengthRatio * math.Sin(t.direction)

	if math.Abs(t.wheelTurnDirection) > epsilon {
		effectiveTurnAngle := math.Asin(t.speed * math.Sin(t.wheelTurnDirection * 2) / math.Sqrt(t.speed * t.speed + t.wheelDistance * t.wheelDistance + 2 * t.speed * t.length * math.Cos(t.wheelTurnDirection * 2)))
		t.direction += effectiveTurnAngle
		if t.direction > math.Pi {
			t.direction -= 2 * math.Pi
		} else if t.direction < -math.Pi {
			t.direction += 2 * math.Pi
		}
	}

	rearWheelX += t.speed * math.Cos(t.direction)
	rearWheelY += t.speed * math.Sin(t.direction)
	t.frontX = rearWheelX + t.length * rearWheelLengthRatio * math.Cos(t.direction)
	t.frontY = rearWheelY + t.length * rearWheelLengthRatio * math.Sin(t.direction)
}

func (t *truck) bump(truckEdge *edgeLine, courseEdgeLine *edgeLine) {
	truckVelocityX := t.speed * math.Cos(t.direction) + t.bumpVelocityX
	truckVelocityY := t.speed * math.Sin(t.direction) + t.bumpVelocityY
	truckSpeed := math.Sqrt(truckVelocityX * truckVelocityX + truckVelocityY * truckVelocityY)
	truckMovementDirection := math.Atan2(truckVelocityY, truckVelocityX)

	courseEdgeLineDirection := courseEdgeLine.getDirection()
	opposingForceMagnitude := bumpForceCoefficient * truckSpeed * math.Abs(math.Sin(courseEdgeLineDirection - truckMovementDirection))

	t.bumpVelocityX = truckVelocityX + opposingForceMagnitude * math.Cos(courseEdgeLine.frontDirection)
	t.bumpVelocityY = truckVelocityY + opposingForceMagnitude * math.Sin(courseEdgeLine.frontDirection)
	t.speed = 0

	t.pushBack(truckEdge, courseEdgeLine)
}

func (t *truck) pushBack(truckEdge *edgeLine, courseEdgeLine *edgeLine) {
	truckEdgeEndpoints := truckEdge.getStrokeLine()

	var oppositeX float64
	var oppositeY float64
	if !courseEdgeLine.isInFront(truckEdgeEndpoints.x1, truckEdgeEndpoints.y1) {
		oppositeX = truckEdgeEndpoints.x1
		oppositeY = truckEdgeEndpoints.y1
	} else if !courseEdgeLine.isInFront(truckEdgeEndpoints.x2, truckEdgeEndpoints.y2) {
		oppositeX = truckEdgeEndpoints.x2
		oppositeY = truckEdgeEndpoints.y2
	} else {
		return
	}

	if courseEdgeLine.isVertical() {
		if truckEdge.isHorizontal() { return }
		if oppositeY < courseEdgeLine.lowX {
			oppositeX = truckEdge.getX(courseEdgeLine.lowX)
		} else if oppositeY > courseEdgeLine.highX {
			oppositeX = truckEdge.getX(courseEdgeLine.highX)
		}
		t.frontX -= oppositeX - courseEdgeLine.c
		return
	}

	courseLineIntersectX, courseLineIntersectY, lineSection := courseEdgeLine.getClosestPoint(oppositeX, oppositeY)
	shouldRecomputeOppositePoint := lineSection != lineSection_Middle
	if shouldRecomputeOppositePoint {
		if truckEdge.isVertical() {
			oppositeY = (courseLineIntersectX - oppositeX) / courseEdgeLine.m + courseLineIntersectY
		} else {
			oppositeX = (courseLineIntersectX + (courseLineIntersectY - truckEdge.c) * courseEdgeLine.m) / (courseEdgeLine.m * truckEdge.m + 1)
			oppositeY = truckEdge.getY(oppositeX)
		}
	}

	pushDistance := math.Sqrt(sqr(courseLineIntersectY - oppositeY) + sqr(courseLineIntersectX - oppositeX))
	pushAngle := math.Atan2(courseLineIntersectY - oppositeY, courseLineIntersectX - oppositeX)
	t.frontX += pushDistance * math.Cos(pushAngle)
	t.frontY += pushDistance * math.Sin(pushAngle)
}

func sqr(x float64) float64 { return x * x }

func (t *truck) getCenter() (x float64, y float64) {
	return t.frontX - math.Cos(t.direction) * t.length / 2, t.frontY - math.Sin(t.direction) * t.length / 2
}

const (
	acceleration = 0.03
	frictionFactor = 0.95
	breakFactor = 0.9
	bumpForceCoefficient = 2.0
	bumpFrictionFactor = 0.95
	maximumStraightForwardSpeed = 4.0
	maximumTurningForwardSpeed = 3.0
	maximumReverseSpeed = 1.5
	idleRpm = 600.0
	maximumRpm = 1400.0
	maximumTurnAngle = math.Pi / 4
	turnSpeed = maximumTurnAngle / 15
	reversingSpeedThreshold = 0.01
	reversingCountDownStart = 10

	epsilon = 0.00001
)
