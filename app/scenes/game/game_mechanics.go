package game

import (
	"log"
	"math"
	"slices"
	"time"

	"github.com/bhaeussermann/semitruck/components"
	"github.com/bhaeussermann/semitruck/components/menu"
	"github.com/bhaeussermann/semitruck/scenes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) Update() scenes.SceneChange {
	if (g.displayedScreen == displayedScreen_None) && (g.didCompleteLevel() || g.didTimeExpire()) {
		if g.enginePlayer.IsPlaying() {
			g.enginePlayer.PauseAndStopReading()
		}
		if g.didCompleteLevel() {
			g.displayedScreen = displayedScreen_LevelComplete
			g.cheerPlayer.Rewind()
			g.cheerPlayer.Play()
		} else {
			g.displayedScreen = displayedScreen_TimeExpired
			g.hohPlayer.Rewind()
			g.hohPlayer.Play()
		}
	}

	if (g.displayedScreen == displayedScreen_LevelComplete) || (g.displayedScreen == displayedScreen_TimeExpired) {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.cheerPlayer.Pause()
			g.hohPlayer.Pause()
			return scenes.SceneChange{GetNextScene: g.exitToScene}
		}
		return scenes.SceneChange{};
	}
	
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if g.displayedScreen == displayedScreen_None {
			g.displayedScreen = displayedScreen_Menu
		} else {
			g.displayedScreen = displayedScreen_None
		}
		if g.displayedScreen == displayedScreen_Menu {
			g.pauseTimer()
			g.enginePlayer.PauseAndStopReading()
			g.initializeMenu.Do(g.createMenu)
		} else {
			g.resumeTimer()
		}
	}

	if g.displayedScreen == displayedScreen_Menu {
		menuItemSelectionIndex := g.menu.Update()
		switch menuItemSelectionIndex {
		case 0:
			g.resumeTimer()
			g.displayedScreen = displayedScreen_None
		case 1:
			return scenes.SceneChange{GetNextScene: g.exitToScene}
		default:
			return scenes.SceneChange{}
		}
	}

	g.processTruckMovementAndCollisions()
	g.processTrailerMovementAndCollisions()
	g.updateViewLocation()

	g.engineStream.SetRPM(g.truck.getEngineRPM())
	if !g.enginePlayer.IsPlaying() {
		g.enginePlayer.Play()
	}

	return scenes.SceneChange{}
}

func (g *Game) pauseTimer() {
	g.isTimerRunning = false
	g.accruedElapsedDuration += time.Since(g.continueTime)
}

func (g *Game) resumeTimer() {
	g.isTimerRunning = true
	g.continueTime = time.Now()
}

func (g *Game) getElapsedDuration() time.Duration {
	elapsedDuration := g.accruedElapsedDuration
	if g.isTimerRunning {
		elapsedDuration += time.Since(g.continueTime)
	}
	if elapsedDuration >= timeLimit { return timeLimit }
	return elapsedDuration
}

func (g *Game) createMenu() {
	menuItemTexts := []string{
		"Continue",
		"Exit to menu",
	}
	var error error
	g.menu, error = menu.NewMenu(menuItemTexts)
	if error != nil {
		log.Fatal(error)
	}
}

func (g *Game) didCompleteLevel() bool {
	return g.isSemitrailerInDestination() && time.Now().After(g.completionTime.Add(completionScreenDelay))
}

func (g *Game) didTimeExpire() bool {
	return g.getElapsedDuration() >= timeLimit
}

func (g *Game) processTruckMovementAndCollisions() {
	truck := g.truck
	initialTruckFrontX, initialTruckFrontY := truck.frontX, truck.frontY

	truck.updateMovement()

	speedBeforeCollision := truck.speed
	if g.processTruckCollisions() {
		isStuck := g.isColliding()
		if isStuck {
			truck.frontX, truck.frontY = initialTruckFrontX, initialTruckFrontY
			truck.bumpVelocityX = 0
			truck.bumpVelocityY = 0
			truck.speed = 0
		}

		if math.Abs(speedBeforeCollision) >= bumpSpeedThreshold {
			g.bumpPlayer.Rewind()
			g.bumpPlayer.Play()
		}
	}

	if truck.isReversing() {
		if !g.beepPlayer.IsPlaying() {
			g.beepPlayer.Rewind()
			g.beepPlayer.Play()
		}
	} else if g.beepPlayer.IsPlaying() {
		g.beepPlayer.PauseAndStopReading()
	}
}

func (g *Game) processTrailerMovementAndCollisions() {
	g.processTrailerMovement()

	if g.semitrailer.isCoupled() {
		speedBeforeCollision := g.truck.speed
		if (g.processTrailerCollisions() && (math.Abs(speedBeforeCollision) >= bumpSpeedThreshold)) {
			g.bumpPlayer.Rewind()
			g.bumpPlayer.Play()
		}
	}
}

func (g *Game) processTrailerMovement() {
	semitrailer := g.semitrailer
	if !semitrailer.isCoupled() && !g.isSemitrailerInDestination() {
		truckCouplingX, truckCouplingY := g.truck.getCouplingPlateLocation()
		trailerCouplingX, trailerCouplingY := semitrailer.getKingPinLocation()
		couplingDistance := math.Sqrt(sqr(truckCouplingX - trailerCouplingX) + sqr(truckCouplingY - trailerCouplingY))
		if couplingDistance <= couplingSnapDistance {
			semitrailer.couple(g.truck)
		}
	}

	if semitrailer.isCoupled() {
		truckCouplingX, truckCouplingY := g.truck.getCouplingPlateLocation()
		semitrailer.pull(truckCouplingX, truckCouplingY)
		semitrailer.moveFromBumpVelocity()

		if g.semitrailer.hasBumpVelocity() {
			g.semitrailer.pullTruck()
		}

		if g.isSemitrailerInDestination() {
			g.semitrailer.couple(nil)
			g.pauseTimer()
			g.completionTime = time.Now()
		}
	}
}

func (g *Game) processTruckCollisions() bool {
	truck := g.truck
	obstacleEdgeLines := g.courseEdgeLines
	if !g.semitrailer.isCoupled() {
		obstacleEdgeLines = append(getEdges(g.semitrailer), obstacleEdgeLines...)
	}

	if g.processCollisions(truck, obstacleEdgeLines) {
		return true
	}

	if !g.semitrailer.isCoupled() {
		return false
	}

	trailerEdgesSansFront := getEdges(g.semitrailer)[1:]
	for _, truckEdge := range getEdges(truck) {
		if slices.ContainsFunc(trailerEdgesSansFront, truckEdge.intersectsLine) {
			if truck.speed < 0 {
				truck.moveForward(-truck.speed)
			}
			truck.speed = 0
			truck.bumpVelocityX = 0
			truck.bumpVelocityY = 0
			return true
		}
	}

	return false
}

func (g *Game) processTrailerCollisions() bool {
	return g.processCollisions(g.semitrailer, g.courseEdgeLines)
}

func (g *Game) processCollisions(vehicle vehicle, obstacleEdgeLines []*edgeLine) bool {
	vehicleEdges := getEdges(vehicle)
	vehicleCenterX, vehicleCenterY := getCenter(vehicle)
	for _, vehicleEdge := range vehicleEdges {
		for _, obstacleEdgeLine := range obstacleEdgeLines {
			if vehicleEdgeSkipsOverEdgeLine(vehicleCenterX, vehicleCenterY, vehicleEdge, obstacleEdgeLine, g.courseEdgeLines) {
				bump(vehicle, vehicleEdge, obstacleEdgeLine)
				return true
			}
		}
	}

	intersectingLinePairs := []*intersectingLinePair{}
	for _, vehicleEdge := range vehicleEdges {
		for _, obstacleEdgeLine := range obstacleEdgeLines {
			if vehicleEdge.intersectsLine(obstacleEdgeLine) {
				intersectingLinePairs = append(intersectingLinePairs, &intersectingLinePair{vehicleEdge, obstacleEdgeLine})
			}
		}
	}

	if len(intersectingLinePairs) == 0 {
		return false
	}

	vehicleEdge, edgeLine := getDeepestIntersectingVehicleEdgeAndEdgeLine(intersectingLinePairs)
	bump(vehicle, vehicleEdge, edgeLine)
	return true
}

func (g *Game) isColliding() bool {
	obstacleEdgeLines := append(getEdges(g.semitrailer), g.courseEdgeLines...)
	for _, truckEdge := range getEdges(g.truck) {
		for _, obstacleEdgeLine := range obstacleEdgeLines {
			if truckEdge.genuinelyIntersectsLineNotJustTouching(obstacleEdgeLine) {
				return true
			}
		}
	}
	return false
}

func vehicleEdgeSkipsOverEdgeLine(truckCenterX float64, truckCenterY float64, vehicleEdgeLine *edgeLine, edgeLine *edgeLine, allEdgeLines []*edgeLine) bool {
	vehicleStrokeLine := vehicleEdgeLine.getStrokeLine()
	isPoint1OnSameSide := edgeLine.arePointsOnSameSide(truckCenterX, truckCenterY, vehicleStrokeLine.x1, vehicleStrokeLine.y1)
	isPoint2OnSameSide := edgeLine.arePointsOnSameSide(truckCenterX, truckCenterY, vehicleStrokeLine.x2, vehicleStrokeLine.y2)

	if isPoint1OnSameSide || isPoint2OnSameSide { return false }

	_, _, point1ClosestPointOnEdgeLine := edgeLine.getClosestPoint(vehicleStrokeLine.x1, vehicleStrokeLine.y1)
	_, _, point2ClosestPointOnEdgeLine := edgeLine.getClosestPoint(vehicleStrokeLine.x2, vehicleStrokeLine.y2)

	skipsOverEdgeLine := (point1ClosestPointOnEdgeLine != lineSection_Middle) && (point2ClosestPointOnEdgeLine != lineSection_Middle) && (point1ClosestPointOnEdgeLine != point2ClosestPointOnEdgeLine)
	if !skipsOverEdgeLine { return false }

	for _, otherEdgeLine := range allEdgeLines {
		if (otherEdgeLine != edgeLine) && (vehicleEdgeLine.intersectsLine(otherEdgeLine)) {
			return true
		}
	}

	return false
}

func getDeepestIntersectingVehicleEdgeAndEdgeLine(intersectingLinePairs []*intersectingLinePair) (*edgeLine, *edgeLine) {
	if len(intersectingLinePairs) == 1 {
		return intersectingLinePairs[0].vehicleEdge, intersectingLinePairs[0].edgeLine
	}
	edgeLineEnds := []point{}
	for _, intersectingLinePair := range intersectingLinePairs {
		strokeLine := intersectingLinePair.edgeLine.getStrokeLine()
		edgeLineEnds = append(edgeLineEnds, point{strokeLine.x1, strokeLine.y1}, point{strokeLine.x2, strokeLine.y2})
	}
	for _, edgeLineEnd := range edgeLineEnds {
		linePairsWithCommonPoint := getLinePairsWithCommonPoint(intersectingLinePairs, edgeLineEnd)
		if len(linePairsWithCommonPoint) > 1 {
			var maximumIntersectDepth float64 = math.Inf(-1)
			var maximumInterceptEdgeLine *edgeLine = nil
			for _, linePair := range linePairsWithCommonPoint {
				intersectPoint := linePair.edgeLine.getIntersectPoint(linePair.vehicleEdge)
				intersectDepth := sqr(intersectPoint.y - edgeLineEnd.y) + sqr(intersectPoint.x - edgeLineEnd.x)
				if intersectDepth > maximumIntersectDepth {
					maximumIntersectDepth = intersectDepth
					maximumInterceptEdgeLine = linePair.edgeLine
				}
			}
			oppositeVehicleEdge := intersectingLinePairs[0].vehicleEdge
			for _, intersectingLinePair := range intersectingLinePairs {
				if intersectingLinePair.edgeLine != maximumInterceptEdgeLine {
					oppositeVehicleEdge = intersectingLinePair.vehicleEdge
				}
			}
			return oppositeVehicleEdge, maximumInterceptEdgeLine
		}
	}
	return intersectingLinePairs[0].vehicleEdge, intersectingLinePairs[0].edgeLine
}

func getLinePairsWithCommonPoint(intersectingLinesPairs []*intersectingLinePair, point point) []*intersectingLinePair {
	linePairsWithCommonPoint := []*intersectingLinePair{}
	for _, intersectingLinesPair := range intersectingLinesPairs {
		strokeLine := intersectingLinesPair.edgeLine.getStrokeLine()
		if (strokeLine.x1 == point.x && strokeLine.y1 == point.y) || (strokeLine.x2 == point.x && strokeLine.y2 == point.y) {
			linePairsWithCommonPoint = append(linePairsWithCommonPoint, intersectingLinesPair)
		}
	}
	return linePairsWithCommonPoint
}

type intersectingLinePair struct {
	vehicleEdge *edgeLine
	edgeLine *edgeLine
}

func (g *Game) isSemitrailerInDestination() bool {
	frontLeft, rearLeft, frontRight, rearRight := getCorners(g.semitrailer)
	return g.semitrailerDestination.containsPoint(frontLeft.X, frontLeft.Y) &&
		g.semitrailerDestination.containsPoint(frontRight.X, frontRight.Y) &&
		g.semitrailerDestination.containsPoint(rearLeft.X, rearLeft.Y) &&
		g.semitrailerDestination.containsPoint(rearRight.X, rearRight.Y)
}

func (g *Game) updateViewLocation() {
	truckCenterX, truckCenterY := getCenter(g.truck)

	var left, top float64
	if g.screenSize.X > courseSize.X {
		left = (courseSize.X - g.screenSize.X) / 2
	} else {
		left = math.Min(
			math.Max(truckCenterX - g.screenSize.X / 2, 0),
			courseSize.X - g.screenSize.X,
		)
	}
	if g.screenSize.Y > courseSize.Y {
		top = (courseSize.Y - g.screenSize.Y) / 2
	} else {
		top = math.Min(
			math.Max(truckCenterY - g.screenSize.Y / 2, 0),
			courseSize.Y - g.screenSize.Y,
		)
	}

	g.viewTopLeft = components.Coordinatesf{X: left, Y: top}
}

const (
	bumpSpeedThreshold = 0.5
	completionScreenDelay = 1500 * time.Millisecond
	timeLimit = 30 * time.Second
)
