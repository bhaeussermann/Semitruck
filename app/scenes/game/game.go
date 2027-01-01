package game

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/bhaeussermann/semitruck/components"
	"github.com/bhaeussermann/semitruck/components/menu"
	"github.com/bhaeussermann/semitruck/resources/images"
	"github.com/bhaeussermann/semitruck/resources/sounds"
	"github.com/bhaeussermann/semitruck/scenes"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type Game struct {
	screenSize components.Coordinatesf
	regularTextFaceSource, boldTextFaceSource *text.GoTextFaceSource
	roadImage *ebiten.Image
	truckImage *ebiten.Image
	semitrailerImage *ebiten.Image
	wheelImage *ebiten.Image
	semitrailerDestinationImage *ebiten.Image
	engineStream *engineStream
	enginePlayer *audio.Player
	bumpPlayer *audio.Player
	beepPlayer *audio.Player
	cheerPlayer *audio.Player

	isDisplayingMenu bool
	initializeMenu sync.Once
	menuBackgroundScale float32
	menu *menu.Menu
	exitToScene scenes.GetNextScene
	viewTopLeft components.Coordinatesf

	levelStartTime time.Time
	levelCompletionTime time.Time

	courseBorders []*border
	courseEdgeLines []*edgeLine
	truck *truck
	semitrailer *semitrailer
	semitrailerDestination *semitrailerDestination
}

func NewGame(exitToScene scenes.GetNextScene) (scenes.Scene, error) {
	regularTextFaceSource, error := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if error != nil {
		return nil, error
	}

	boldTextFaceSource, error := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if error != nil {
		return nil, error
	}

	roadImage, error := images.Load(images.Road_png)
	if error != nil {
		return nil, error
	}

	truckImage, error := images.Load(images.Truck_png)
	if error != nil {
		return nil, error
	}
	truckSpriteWidth := float64(truckImage.Bounds().Dy())
	truckSpriteLength := float64(truckImage.Bounds().Dx())

	semitrailerImage, error := images.Load(images.Semitrailer_png)
	if error != nil {
		return nil, error
	}
	semitrailerSpriteWidth := float64(semitrailerImage.Bounds().Dy())
	semitrailerSpriteLength := float64(semitrailerImage.Bounds().Dx())

	wheelImage := ebiten.NewImage(truckWheelLength, truckWheelWidth)
	wheelImage.Fill(color.Black)

	if audioContext == nil {
		audioContext = audio.NewContext(sampleRate)
	}
	engineStream := CreateEngineStream()
	enginePlayer, error := audioContext.NewPlayerF32(engineStream)
	if error != nil {
		return nil, error
	}
	enginePlayer.SetBufferSize(time.Millisecond * 100)

	bumpPlayer, error := sounds.LoadWave(audioContext, sounds.Bump_wav)
	if error != nil {
		return nil, error
	}
	beepPlayer, error := sounds.LoadWave(audioContext, sounds.Beep_wav)
	if error != nil {
		return nil, error
	}
	cheerPlayer, error := sounds.LoadMp3(audioContext, sounds.Cheer_mp3)
	if error != nil {
		return nil, error
	}

	courseBorders := []*border{
		createBorder([]point{{courseSize.X - 10, courseSize.Y - 10}, {10, courseSize.Y - 10}, {10, 10}, {courseSize.X - 10, 10}, {courseSize.X - 10, courseSize.Y - 10}}, 20),
		createBorder([]point{{200, 550}, {500, 400}, {650, 380}, {650, 220}}, 20),
		createBorder([]point{{450, 620}, {850, 620}}, 20),
		createBorder([]point{{900, 600}, {1200, 800}}, 20),
	}
	semitrailer := &semitrailer{
		spriteWidth: semitrailerSpriteWidth,
		spriteLength: semitrailerSpriteLength,
		width: semitrailerWidthRatio * semitrailerSpriteWidth,
		length: (1 - semitrailerFrontLengthRatio) * semitrailerSpriteLength,
		wheelsLocation: (semitrailerWheelLengthRatio - semitrailerFrontLengthRatio) * semitrailerSpriteLength,
		kingPinLocation: (kingPinRatio - semitrailerFrontLengthRatio) * semitrailerSpriteLength,
		frontX: 350,
		frontY: 150,
	}
	truck := &truck{
		spriteWidth: truckSpriteWidth,
		spriteLength: truckSpriteLength,
		width: truckWidthRatio * truckSpriteWidth,
		length: (truckRearRatio - truckFrontRatio) * truckSpriteLength,
		wheelDistance: truckSpriteLength * (truckRearWheelLengthRatio - truckFrontWheelLengthRatio),
		couplingPlateLocation: (couplingPlateRatio - truckFrontRatio) * truckSpriteLength,
		frontX: 580,
		frontY: 150,
		semitrailer: semitrailer,
	}
	semitrailerDestination := createSemitrailerDestination(
		900, 250,
		semitrailer.spriteWidth * semitrailerDestinationSizeFactor,
		semitrailer.spriteLength * semitrailerDestinationSizeFactor,
		math.Pi / 8,
	)
	return &Game{
		regularTextFaceSource: regularTextFaceSource,
		boldTextFaceSource: boldTextFaceSource,
		roadImage: roadImage,
		truckImage: truckImage,
		semitrailerImage: semitrailerImage,
		wheelImage: wheelImage,
		semitrailerDestinationImage: getSemitrailerDestinationImage(semitrailerDestination),
		engineStream: engineStream,
		enginePlayer: enginePlayer,
		bumpPlayer: bumpPlayer,
		beepPlayer: beepPlayer,
		cheerPlayer: cheerPlayer,
		exitToScene: exitToScene,
		menuBackgroundScale: 1,
		viewTopLeft: components.Coordinatesf{},
		levelStartTime: time.Now(),
		courseBorders: courseBorders,
		courseEdgeLines: getAllEdgeLines(courseBorders),
		truck: truck,
		semitrailer: semitrailer,
		semitrailerDestination: semitrailerDestination,
		screenSize: components.Coordinatesf{},
		isDisplayingMenu: false,
		initializeMenu: sync.Once{},
		menu: &menu.Menu{},
	}, nil
}

func getSemitrailerDestinationImage(semitrailerDestination *semitrailerDestination) *ebiten.Image {
	const lineWidth = 8
	const padding = lineWidth / 2
	const lineLength = 30

	semitrailerDestinationImage := ebiten.NewImage(int(semitrailerDestination.length), int(semitrailerDestination.width))
	path := vector.Path{}
	path.MoveTo(padding + lineLength, padding)
	path.LineTo(padding, padding)
	path.LineTo(padding, padding + lineLength)
	path.MoveTo(float32(semitrailerDestination.length - padding - lineLength), padding)
	path.LineTo(float32(semitrailerDestination.length - padding), padding)
	path.LineTo(float32(semitrailerDestination.length - padding), padding + lineLength)
	path.MoveTo(float32(semitrailerDestination.length - padding - lineLength), float32(semitrailerDestination.width - padding))
	path.LineTo(float32(semitrailerDestination.length - padding), float32(semitrailerDestination.width - padding))
	path.LineTo(float32(semitrailerDestination.length - padding), float32(semitrailerDestination.width - padding - lineLength))
	path.MoveTo(padding + lineLength, float32(semitrailerDestination.width - padding))
	path.LineTo(padding, float32(semitrailerDestination.width - padding))
	path.LineTo(padding, float32(semitrailerDestination.width - padding - lineLength))

	destinationLinesColorScale := ebiten.ColorScale{}
	destinationLinesColorScale.SetR(0.9)
	destinationLinesColorScale.SetG(0.9)
	destinationLinesColorScale.SetB(0)
	vector.StrokePath(
		semitrailerDestinationImage,
		&path,
		&vector.StrokeOptions{Width: lineWidth, LineJoin: vector.LineJoinRound},
		&vector.DrawPathOptions{AntiAlias: true, ColorScale: destinationLinesColorScale})
	return semitrailerDestinationImage
}

func getAllEdgeLines(borders []*border) []*edgeLine {
	edgeLines := []*edgeLine{}
	for _, border := range borders {
		edgeLines = append(edgeLines, border.edges[0].getStartEdgeLine(), border.edges[len(border.edges)-1].getEndEdgeLine())
		for _, edge := range border.edges {
			edgeLines = slices.Concat(edgeLines, edge.getEdgeLines())
		}
	}
	return edgeLines
}

func (g *Game) SetScreenSize(width int, height int) {
	g.screenSize = components.Coordinatesf{X: float64(width), Y: float64(height)}
	if g.isDisplayingMenu {
		g.menu.SetScreenSize(width, height)
	}
}

func (g *Game) Update() scenes.SceneChange {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.isDisplayingMenu = !g.isDisplayingMenu
		if g.isDisplayingMenu {
			g.enginePlayer.PauseAndStopReading()
			g.initializeMenu.Do(g.createMenu)
		}
	}

	if g.isDisplayingMenu {
		menuItemSelectionIndex := g.menu.Update()
		switch menuItemSelectionIndex {
		case 0:
			g.isDisplayingMenu = false
		case 1:
			return scenes.SceneChange{GetNextScene: g.exitToScene}
		default:
			return scenes.SceneChange{}
		}
	}

	if g.didCompleteLevel() {
		g.enginePlayer.Pause()

		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.cheerPlayer.Pause()
			return scenes.SceneChange{GetNextScene: g.exitToScene}
		}
	} else {
		g.processTruckMovementAndCollisions()
		g.processTrailerMovementAndCollisions()
		g.updateViewLocation()

		g.engineStream.SetRPM(g.truck.getEngineRPM())
		if !g.enginePlayer.IsPlaying() {
			g.enginePlayer.Play()
		}
	}

	return scenes.SceneChange{}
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
	return g.isSemitrailerInDestination() && time.Now().After(g.levelCompletionTime.Add(completionScreenDelay))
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
			g.levelCompletionTime = time.Now()
			g.cheerPlayer.Rewind()
			g.cheerPlayer.Play()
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

func (g *Game) Draw(screen *ebiten.Image) {
	if g.isDisplayingMenu {
		g.menuBackgroundScale = MaxF32(menuBackgroundTargetScale, g.menuBackgroundScale - menuBackgroundFadeSpeed)
	} else {
		g.menuBackgroundScale = MinF32(1, g.menuBackgroundScale + menuBackgroundFadeSpeed)
	}
	colorScale := ebiten.ColorScale{}
	colorScale.Scale(g.menuBackgroundScale, g.menuBackgroundScale, g.menuBackgroundScale, 1)

	g.drawRoad(screen, colorScale)
	g.drawSemitrailerDestination(screen, colorScale)
	edgeStripeColorScale := ebiten.ColorScale{}
	edgeStripeColorScale.SetG(0)
	edgeStripeColorScale.SetB(0)
	edgeStripeColorScale.Scale(g.menuBackgroundScale, g.menuBackgroundScale, g.menuBackgroundScale, 1)
	for _, border := range g.courseBorders {
		g.drawBorder(screen, border, colorScale, edgeStripeColorScale)
	}
	g.drawTruck(screen, colorScale)
	g.drawSemitrailer(screen, colorScale)

	if g.isDisplayingMenu {
		g.menu.Draw(screen)
	} else if g.didCompleteLevel() {
		g.drawLevelCompletionStats(screen)
	}
}

func MaxF32(x float32, y float32) float32 {
	if x >= y {
		return x
	} else {
		return y
	}
}

func MinF32(x float32, y float32) float32 {
	if x <= y {
		return x
	} else {
		return y
	}
}

func (g *Game) drawLevelCompletionStats(screen *ebiten.Image) {
	const windowWidth = 600
	var windowBackgroundColor = color.RGBA{0, 0, 0, 128}
	const headingTextSize = 36.0
	const bodyTextSize = 24.0
	const textMargin = 10.0
	
	headingTextFace := text.GoTextFace{
		Source: g.boldTextFaceSource,
		Size: headingTextSize,
	}
	bodyTextFace := text.GoTextFace{
		Source: g.regularTextFaceSource,
		Size: bodyTextSize,
	}

	var windowHeight float64 = textMargin + headingTextSize + textMargin * 2 + bodyTextSize + textMargin * 2 + bodyTextSize + textMargin * 2
	vector.FillRect(screen, float32((g.screenSize.X - windowWidth) / 2), float32((g.screenSize.Y - windowHeight) / 2), windowWidth, float32(windowHeight), windowBackgroundColor, false)
	centerX := g.screenSize.X / 2
	lineY := (g.screenSize.Y - windowHeight) / 2 + textMargin
	drawText(screen, centerX, lineY, "Level Complete", &headingTextFace, text.AlignCenter)
	lineY += headingTextSize + textMargin * 2
	completionDuration := g.levelCompletionTime.Sub(g.levelStartTime)
	completionDurationLine := fmt.Sprintf(
		"Completion time: %02d:%02d.%03d",
		completionDuration / time.Minute,
		completionDuration % time.Minute / time.Second,
		completionDuration % time.Second / time.Millisecond)
	drawText(screen, centerX, lineY, completionDurationLine, &bodyTextFace, text.AlignCenter)
	lineY += bodyTextSize + textMargin * 2
	drawText(screen, centerX, lineY, "Press ENTER to continue", &bodyTextFace, text.AlignCenter)
}

func drawText(screen *ebiten.Image, x, y float64, textString string, textFace *text.GoTextFace, alignment text.Align) {
	drawGeom := ebiten.GeoM{}
	drawGeom.Translate(x, y)
	drawOptions := &text.DrawOptions{
		DrawImageOptions: ebiten.DrawImageOptions{
			GeoM: drawGeom,
		},
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: alignment,
		},
	}
	text.Draw(screen, textString, textFace, drawOptions)
}

func (g *Game) drawRoad(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	imageWidth, imageHeight := g.roadImage.Bounds().Dx(), g.roadImage.Bounds().Dy()
	leftBound := -(int(g.viewTopLeft.X) % imageWidth)
	if leftBound > 0 { leftBound -= imageWidth }
	topBound := -(int(g.viewTopLeft.Y) % imageHeight)
	if topBound > 0 { topBound -= imageHeight }

	for x := leftBound; x < int(g.screenSize.X); x += imageWidth {
		for y := topBound; y < int(g.screenSize.Y); y += imageHeight {
			geom := ebiten.GeoM{}
			geom.Translate(float64(x), float64(y))
			screen.DrawImage(g.roadImage, &ebiten.DrawImageOptions{ColorScale: colorScale, GeoM: geom})
		}
	}
}

func (g *Game) drawBorder(screen *ebiten.Image, border *border, colorScale ebiten.ColorScale, edgeStripeColorScale ebiten.ColorScale) {
	path := vector.Path{}
	startLine := border.edges[0].centerLine
	path.MoveTo(float32(startLine.x1 - g.viewTopLeft.X), float32(startLine.y1 - g.viewTopLeft.Y))
	for _, borderEdge := range border.edges {
		path.LineTo(float32(borderEdge.centerLine.x2 - g.viewTopLeft.X), float32(borderEdge.centerLine.y2 - g.viewTopLeft.Y))
	}
	vector.StrokePath(
		screen,
		&path,
		&vector.StrokeOptions{Width: float32(border.width)},
		&vector.DrawPathOptions{AntiAlias: false, ColorScale: colorScale})

	g.drawEdgeStripes(screen, border, edgeStripeColorScale)
}

func (g *Game) drawEdgeStripes(screen *ebiten.Image, border *border, colorScale ebiten.ColorScale) {
	path := vector.Path{}
	edgeStripePoint := float64(edgeStripeGap + edgeStripeWidth / 2)
	for _, edge := range border.edges {
		centerLine := edge.centerLine
		edgeLength := math.Sqrt(sqr(centerLine.y2 - centerLine.y1) + sqr(centerLine.x2 - centerLine.x1))
		edgeAngle := math.Atan2(centerLine.y2 - centerLine.y1, centerLine.x2 - centerLine.x1)
		stripeEndOffsetX := -edge.width / 2 * math.Sin(edgeAngle)
		stripeEndOffsetY := edge.width / 2 * math.Cos(edgeAngle)

		for ; edgeStripePoint < edgeLength - edgeStripeWidth / 2; edgeStripePoint += edgeStripeWidth + edgeStripeGap {
			stripeMidpointX := ((edgeLength - edgeStripePoint) * centerLine.x1 + edgeStripePoint * centerLine.x2) / edgeLength
			stripeMidpointY := ((edgeLength - edgeStripePoint) * centerLine.y1 + edgeStripePoint * centerLine.y2) / edgeLength
			path.MoveTo(float32(stripeMidpointX - stripeEndOffsetX - g.viewTopLeft.X), float32(stripeMidpointY - stripeEndOffsetY - g.viewTopLeft.Y))
			path.LineTo(float32(stripeMidpointX + stripeEndOffsetX - g.viewTopLeft.X), float32(stripeMidpointY + stripeEndOffsetY - g.viewTopLeft.Y))
		}
		edgeStripePoint = math.Max(edgeStripePoint - edgeLength, edgeStripeWidth)
	}

	vector.StrokePath(
		screen,
		&path,
		&vector.StrokeOptions{Width: float32(edgeStripeWidth)},
		&vector.DrawPathOptions{AntiAlias: false, ColorScale: colorScale})
}

func (g *Game) drawSemitrailerDestination(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	geom := ebiten.GeoM{}
	geom.Rotate(g.semitrailerDestination.direction)
	geom.Translate(g.semitrailerDestination.topLeft.X - g.viewTopLeft.X, g.semitrailerDestination.topLeft.Y - g.viewTopLeft.Y)
	drawImageOptions := &ebiten.DrawImageOptions{
		ColorScale: colorScale,
		GeoM: geom,
		Filter: ebiten.FilterLinear,
	}
	screen.DrawImage(g.semitrailerDestinationImage, drawImageOptions)
}

func (g *Game) drawTruck(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	g.drawTruckWheel(screen, -g.truck.width / 2 + float64(truckWheelWidth) / 2)
	g.drawTruckWheel(screen, g.truck.width / 2 - float64(truckWheelWidth) / 2)

	geom := ebiten.GeoM{}
	geom.Translate(-g.truck.spriteLength * (1 - truckFrontRatio), -g.truck.spriteWidth / 2)
	geom.Rotate(g.truck.direction)
	geom.Translate(g.truck.frontX - g.viewTopLeft.X, g.truck.frontY - g.viewTopLeft.Y)
	drawImageOptions := &ebiten.DrawImageOptions{
		ColorScale: colorScale,
		GeoM: geom,
		Filter: ebiten.FilterLinear,
	}
	screen.DrawImage(g.truckImage, drawImageOptions)
}

func (g *Game) drawTruckWheel(screen *ebiten.Image, offset float64) {
	geom := ebiten.GeoM{}
	geom.Translate(-float64(truckWheelLength) / 2, -float64(truckWheelWidth) / 2)
	geom.Rotate(g.truck.wheelTurnDirection)
	geom.Translate(-g.truck.length * truckFrontWheelLengthRatio, offset)
	geom.Rotate(g.truck.direction)
	geom.Translate(g.truck.frontX - g.viewTopLeft.X, g.truck.frontY - g.viewTopLeft.Y)
	screen.DrawImage(g.wheelImage, &ebiten.DrawImageOptions{GeoM: geom})
}

func (g *Game) drawSemitrailer(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	geom := ebiten.GeoM{}
	geom.Translate(-g.semitrailer.spriteLength * (1 - semitrailerFrontLengthRatio), -g.semitrailer.spriteWidth / 2)
	geom.Rotate(g.semitrailer.direction)
	geom.Translate(g.semitrailer.frontX - g.viewTopLeft.X, g.semitrailer.frontY - g.viewTopLeft.Y)
	drawImageOptions := &ebiten.DrawImageOptions{
		ColorScale: colorScale,
		GeoM: geom,
		Filter: ebiten.FilterLinear,
	}
	screen.DrawImage(g.semitrailerImage, drawImageOptions)
}

var courseSize = components.Coordinatesf{X: 1600, Y: 1400}
var audioContext *audio.Context

const (
	menuBackgroundTargetScale float32 = 0.5
	menuBackgroundFadeSpeed float32 = 0.05

	edgeStripeWidth = 15.0
	edgeStripeGap = 20.0

	truckWidthRatio = 0.775
	truckFrontRatio = 0.01
	truckRearRatio = 0.98
	truckFrontWheelLengthRatio = 0.15
	truckRearWheelLengthRatio = 0.85
	truckWheelLength = 30
	truckWheelWidth = 12
	couplingPlateRatio = 0.9

	semitrailerWidthRatio = 0.9
	semitrailerFrontLengthRatio = 0.3
	semitrailerWheelLengthRatio = 0.7
	kingPinRatio = 0.15
	couplingSnapDistance = 4.0

	semitrailerDestinationSizeFactor = 1.2

	bumpSpeedThreshold = 0.5

	completionScreenDelay = 1500 * time.Millisecond
)
