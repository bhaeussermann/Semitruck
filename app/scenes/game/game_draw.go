package game

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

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

func getHeadingTextFace() (*text.GoTextFace, error) {
	boldTextFaceSource, error := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if error != nil {
		return nil, error
	}
	headingTextFace := text.GoTextFace{
		Source: boldTextFaceSource,
		Size: headingTextSize,
	}
	return &headingTextFace, nil
}

func getBodyTextFace() (*text.GoTextFace, error) {
	regularTextFaceSource, error := getRegularTextFaceSource()
	if error != nil {
		return nil, error
	}
	bodyTextFace := text.GoTextFace{
		Source: regularTextFaceSource,
		Size: bodyTextSize,
	}
	return &bodyTextFace, nil
}

func getHudTextFace() (*text.GoTextFace, error) {
	regularTextFaceSource, error := getRegularTextFaceSource()
	if error != nil {
		return nil, error
	}
	hudTextFace := text.GoTextFace{
		Source: regularTextFaceSource,
		Size: bodyTextSize,
	}
	return &hudTextFace, nil
}

func getRegularTextFaceSource() (*text.GoTextFaceSource, error) {
	regularTextFaceSource, error := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if error != nil {
		return nil, error
	}
	return regularTextFaceSource, nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.displayedScreen == displayedScreen_Menu {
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
	g.drawTimeLimit(screen, colorScale)

	switch g.displayedScreen {
	case displayedScreen_Menu:
		g.menu.Draw(screen)
	case displayedScreen_LevelComplete:
		g.drawLevelCompletionStats(screen, colorScale)
	case displayedScreen_TimeExpired:
		g.drawTimeExpiredMessage(screen, colorScale)
	}
}

func (g *Game) drawLevelCompletionStats(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	var windowHeight float64 = textMargin + headingTextSize + textMargin * 2 + bodyTextSize + textMargin * 2 + bodyTextSize + textMargin * 2
	g.drawInformationWindow(screen, windowHeight)
	centerX := g.screenSize.X / 2
	lineY := (g.screenSize.Y - windowHeight) / 2 + textMargin
	drawText(screen, centerX, lineY, "Level Complete", g.headingTextFace, text.AlignCenter, colorScale)
	lineY += headingTextSize + textMargin * 2
	drawText(screen, centerX, lineY, "Completion time: " + formatDuration(g.accruedElapsedDuration), g.bodyTextFace, text.AlignCenter, colorScale)
	lineY += bodyTextSize + textMargin * 2
	drawText(screen, centerX, lineY, "Press ENTER to continue", g.bodyTextFace, text.AlignCenter, colorScale)
}

func (g *Game) drawTimeExpiredMessage(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	var windowHeight float64 = textMargin + headingTextSize + textMargin * 2 + bodyTextSize + textMargin
	g.drawInformationWindow(screen, windowHeight)
	centerX := g.screenSize.X / 2
	lineY := (g.screenSize.Y - windowHeight) / 2 + textMargin
	drawText(screen, centerX, lineY, "Time's up!", g.headingTextFace, text.AlignCenter, colorScale)
	lineY += headingTextSize + textMargin * 2
	drawText(screen, centerX, lineY, "Press ENTER to continue", g.bodyTextFace, text.AlignCenter, colorScale)
}

func (g *Game) drawInformationWindow(screen *ebiten.Image, windowHeight float64) {
	const windowWidth = 600
	var windowBackgroundColor = color.RGBA{0, 0, 0, 128}

	vector.FillRect(screen, float32((g.screenSize.X - windowWidth) / 2), float32((g.screenSize.Y - windowHeight) / 2), windowWidth, float32(windowHeight), windowBackgroundColor, false)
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
	const edgeStripeWidth = 15.0
	const edgeStripeGap = 20.0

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

func (g *Game) drawTimeLimit(screen *ebiten.Image, colorScale ebiten.ColorScale) {
	const textMargin = 20.0
	
	timeLeft := timeLimit - g.getElapsedDuration()
	drawText(screen, g.screenSize.X - textMargin, textMargin, formatDuration(timeLeft), g.hudTextFace, text.AlignEnd, colorScale)
}

func drawText(screen *ebiten.Image, x, y float64, textString string, textFace *text.GoTextFace, alignment text.Align, colorScale ebiten.ColorScale) {
	drawGeom := ebiten.GeoM{}
	drawGeom.Translate(x, y)
	drawOptions := &text.DrawOptions{
		DrawImageOptions: ebiten.DrawImageOptions{
			GeoM: drawGeom,
			ColorScale: colorScale,
		},
		LayoutOptions: text.LayoutOptions{
			PrimaryAlign: alignment,
		},
	}
	text.Draw(screen, textString, textFace, drawOptions)
}

func formatDuration(duration time.Duration) string {
	return fmt.Sprintf(
		"%02d:%02d.%03d",
		duration / time.Minute,
		duration % time.Minute / time.Second,
		duration % time.Second / time.Millisecond)
}

const (
	headingTextSize = 36.0
	bodyTextSize = 24.0
	hudTextSize = 30.0
	textMargin = 10.0
)
