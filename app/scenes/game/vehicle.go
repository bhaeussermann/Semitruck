package game

import (
	"math"

	"github.com/bhaeussermann/semitruck/components"
)

type vehicle interface {
	getDimensions() *dimensions
	getLocation() *location
	getVelocity() (float64, float64)
	setBumpVelocity(x, y float64)
	move(deltaX, deltaY float64)
}

type dimensions struct {
	Width, Length float64
}

type location struct {
	FrontX, FrontY float64
	Direction float64
}

func getCorners(vehicle vehicle) (components.Coordinatesf, components.Coordinatesf, components.Coordinatesf, components.Coordinatesf) {
	dimensions := vehicle.getDimensions()
	location := vehicle.getLocation()

	horizontalLength := math.Cos(location.Direction) * dimensions.Length
	verticalLength := math.Sin(location.Direction) * dimensions.Length
	frontLeftX := location.FrontX + math.Sin(location.Direction) * dimensions.Width / 2
	frontLeftY := location.FrontY - math.Cos(location.Direction) * dimensions.Width / 2
	rearLeftX := frontLeftX - horizontalLength
	rearLeftY := frontLeftY - verticalLength
	frontRightX := location.FrontX - math.Sin(location.Direction) * dimensions.Width / 2
	frontRightY := location.FrontY + math.Cos(location.Direction) * dimensions.Width / 2
	rearRightX := frontRightX - horizontalLength
	rearRightY := frontRightY - verticalLength

	return components.Coordinatesf{ X: frontLeftX, Y: frontLeftY },
		components.Coordinatesf{ X: rearLeftX, Y: rearLeftY },
		components.Coordinatesf{ X: frontRightX, Y: frontRightY },
		components.Coordinatesf{ X: rearRightX, Y: rearRightY }
}

func getEdges(vehicle vehicle) []*edgeLine {
	frontLeft, rearLeft, frontRight, rearRight := getCorners(vehicle)
	direction := vehicle.getLocation().Direction

	return []*edgeLine{
		createEdgeLine(frontLeft.X, frontLeft.Y, frontRight.X, frontRight.Y, direction),
		createEdgeLine(rearLeft.X, rearLeft.Y, rearRight.X, rearRight.Y, direction + math.Pi),
		createEdgeLine(frontLeft.X, frontLeft.Y, rearLeft.X, rearLeft.Y, direction - math.Pi / 2),
		createEdgeLine(frontRight.X, frontRight.Y, rearRight.X, rearRight.Y, direction + math.Pi / 2),
	}
}

func getCenter(vehicle vehicle) (x float64, y float64) {
	location := vehicle.getLocation()
	dimensions := vehicle.getDimensions()
	return location.FrontX - math.Cos(location.Direction) * dimensions.Length / 2, location.FrontY - math.Sin(location.Direction) * dimensions.Length / 2
}

func bump(vehicle vehicle, vehicleEdge *edgeLine, courseEdgeLine *edgeLine) {
	truckVelocityX, truckVelocityY := vehicle.getVelocity()
	truckSpeed := math.Sqrt(truckVelocityX * truckVelocityX + truckVelocityY * truckVelocityY)
	truckMovementDirection := math.Atan2(truckVelocityY, truckVelocityX)

	courseEdgeLineDirection := courseEdgeLine.getDirection()
	opposingForceMagnitude := bumpForceCoefficient * truckSpeed * math.Abs(math.Sin(courseEdgeLineDirection - truckMovementDirection))
	if opposingForceMagnitude > maximumBumpForce {
		opposingForceMagnitude = maximumBumpForce
	}

	vehicle.setBumpVelocity(
		truckVelocityX + opposingForceMagnitude * math.Cos(courseEdgeLine.frontDirection),
		truckVelocityY + opposingForceMagnitude * math.Sin(courseEdgeLine.frontDirection))
	pushBack(vehicle, vehicleEdge, courseEdgeLine)
}

func pushBack(vehicle vehicle, truckEdge *edgeLine, courseEdgeLine *edgeLine) {
	truckEdgeEndpoints := truckEdge.getStrokeLine()

	var oppositeX, oppositeY float64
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
		vehicle.move(courseEdgeLine.c - oppositeX, 0)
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
	vehicle.move(pushDistance * math.Cos(pushAngle), pushDistance * math.Sin(pushAngle))
}

func sqr(x float64) float64 { return x * x }

const (
	maximumBumpForce = 8.0
	bumpVelocityDecay = 0.95
	epsilon = 0.00001
)
