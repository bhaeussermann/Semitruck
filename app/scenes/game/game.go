package game

import (
	"image/color"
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
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Game struct {
	screenSize components.Coordinatesf
	headingTextFace, bodyTextFace, hudTextFace *text.GoTextFace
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
	hohPlayer *audio.Player

	displayedScreen displayedScreen
	initializeMenu sync.Once
	menuBackgroundScale float32
	menu *menu.Menu
	exitToScene scenes.GetNextScene
	viewTopLeft components.Coordinatesf

	isTimerRunning bool
	continueTime time.Time
	accruedElapsedDuration time.Duration
	completionTime time.Time

	courseBorders []*border
	courseEdgeLines []*edgeLine
	truck *truck
	semitrailer *semitrailer
	semitrailerDestination *semitrailerDestination
}

type displayedScreen byte

const (
	displayedScreen_None = iota
	displayedScreen_Menu
	displayedScreen_LevelComplete
	displayedScreen_TimeExpired
)

func NewGame(exitToScene scenes.GetNextScene) (scenes.Scene, error) {
	headingTextFace, error := getHeadingTextFace()
	if error != nil {
		return nil, error
	}
	bodyTextFace, error := getBodyTextFace()
	if error != nil {
		return nil, error
	}
	hudTextFace, error := getHudTextFace()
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
	hohPlayer, error := sounds.LoadWave(audioContext, sounds.Hoh_wav)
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
	game := &Game{
		headingTextFace: headingTextFace,
		bodyTextFace: bodyTextFace,
		hudTextFace: hudTextFace,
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
		hohPlayer: hohPlayer,
		exitToScene: exitToScene,
		menuBackgroundScale: 1,
		viewTopLeft: components.Coordinatesf{},
		courseBorders: courseBorders,
		courseEdgeLines: getAllEdgeLines(courseBorders),
		truck: truck,
		semitrailer: semitrailer,
		semitrailerDestination: semitrailerDestination,
		screenSize: components.Coordinatesf{},
		displayedScreen: displayedScreen_None,
		initializeMenu: sync.Once{},
		menu: &menu.Menu{},
	}
	game.resumeTimer()
	return game, nil
}

func getAllEdgeLines(borders []*border) []*edgeLine {
	edgeLines := []*edgeLine{}
	for _, border := range borders {
		edgeLines = append(edgeLines, border.edges[0].getStartEdgeLine(), border.edges[len(border.edges) - 1].getEndEdgeLine())
		for _, edge := range border.edges {
			edgeLines = slices.Concat(edgeLines, edge.getEdgeLines())
		}
	}
	return edgeLines
}

func (g *Game) SetScreenSize(width int, height int) {
	g.screenSize = components.Coordinatesf{X: float64(width), Y: float64(height)}
	if g.displayedScreen == displayedScreen_Menu {
		g.menu.SetScreenSize(width, height)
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

var courseSize = components.Coordinatesf{X: 1600, Y: 1400}
var audioContext *audio.Context

const (
	menuBackgroundTargetScale float32 = 0.5
	menuBackgroundFadeSpeed float32 = 0.05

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
)
