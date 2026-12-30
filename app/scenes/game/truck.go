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
	semitrailer *semitrailer
}

func (t *truck) getDimensions() *dimensions {
	return &dimensions{t.width, t.length}
}

func (t *truck) getLocation() *location {
	return &location{t.frontX, t.frontY, t.direction}
}

func (t *truck) getVelocity() (float64, float64) {
	return t.speed * math.Cos(t.direction) + t.bumpVelocityX, t.speed * math.Sin(t.direction) + t.bumpVelocityY
}

func (t *truck) setBumpVelocity(x, y float64) {
	t.bumpVelocityX = x
	t.bumpVelocityY = y
	t.speed = 0
}

func (t *truck) move(deltaX, deltaY float64) {
	t.frontX += deltaX
	t.frontY += deltaY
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
		maximumSpeed := maximumStraightForwardSpeed * ((1 - turningFactor) + turningSpeedFactor * turningFactor)
		if t.semitrailer.isCoupled() {
			maximumSpeed *= pullSpeedFactor
		}
		t.speed = math.Min(maximumSpeed, t.speed + acceleration)
	} else if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		if t.speed >= acceleration {
			t.speed *= breakFactor
		} else {
			t.speed = math.Max(-maximumReverseSpeed, t.speed - acceleration)
		}
	} else {
		t.speed *= speedDecay
		if math.Abs(t.speed) < epsilon {
			t.speed = 0
		}
	}

	if t.speed < -reversingSpeedThreshold {
		t.reversingCountDown = reversingCountDownStart
	} else if t.reversingCountDown > 0 {
		t.reversingCountDown--
	}

	t.bumpVelocityX *= bumpVelocityDecay
	t.bumpVelocityY *= bumpVelocityDecay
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

	rearWheelX, rearWheelY := t.getRearWheelLocation()

	t.move(t.bumpVelocityX, t.bumpVelocityY)
	t.direction = math.Atan2(t.frontY - rearWheelY, t.frontX - rearWheelX)
}

func (t *truck) propel() {
	if math.Abs(t.speed) <= epsilon {
		return
	}

	rearWheelX, rearWheelY := t.getRearWheelLocation()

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
	t.frontX = rearWheelX + t.length * truckRearWheelLengthRatio * math.Cos(t.direction)
	t.frontY = rearWheelY + t.length * truckRearWheelLengthRatio * math.Sin(t.direction)
}

func (t *truck) getFrontWheelLocation() (x, y float64) {
	return t.frontX - t.length * truckFrontWheelLengthRatio * math.Cos(t.direction), t.frontY - t.length * truckFrontWheelLengthRatio * math.Sin(t.direction)
}

func (t *truck) getRearWheelLocation() (x, y float64) {
	return t.frontX - t.length * truckRearWheelLengthRatio * math.Cos(t.direction), t.frontY - t.length * truckRearWheelLengthRatio * math.Sin(t.direction)
}

func (t *truck) moveForward(distance float64) {
	t.frontX += distance * math.Cos(t.direction)
	t.frontY += distance * math.Sin(t.direction)
}

const (
	acceleration = 0.03
	speedDecay = 0.95
	breakFactor = 0.9
	bumpForceCoefficient = 2.0
	maximumStraightForwardSpeed = 4.0
	maximumReverseSpeed = 1.5
	turningSpeedFactor = 0.75
	pullSpeedFactor = 0.7
	idleRpm = 600.0
	maximumRpm = 1400.0
	maximumTurnAngle = math.Pi / 4
	turnSpeed = maximumTurnAngle / 15
	reversingSpeedThreshold = 0.01
	reversingCountDownStart = 10
)
