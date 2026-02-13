package main

import (
	_ "embed"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed interstellar.kage
var shaderSrc []byte

const (
	screenWidth  = 1280
	screenHeight = 720
	numStars     = 3000
	maxDepth     = 1000.0
	maxSpeed     = 8.0
)

type Star struct {
	x, y, z float64
	pz      float64
}

type TextPoint struct {
	x, y, z float64
	pz      float64
}

type Game struct {
	stars      []Star
	textPoints []TextPoint

	speed      float64
	warpFactor float64

	canvas   *ebiten.Image
	shader   *ebiten.Shader
	fontFace font.Face

	engaged    bool
	flashAlpha float64
	time       float64
}

func NewGame() *Game {
	rand.Seed(time.Now().UnixNano())

	shader, err := ebiten.NewShader(shaderSrc)
	if err != nil {
		log.Fatal(err)
	}

	tt, err := opentype.Parse(goregular.TTF)
	if err != nil {
		log.Fatal(err)
	}

	face, err := opentype.NewFace(tt, &opentype.FaceOptions{
		Size:    72,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}

	g := &Game{
		speed:    4,
		stars:    make([]Star, numStars),
		canvas:   ebiten.NewImage(screenWidth, screenHeight),
		shader:   shader,
		fontFace: face,
	}

	for i := range g.stars {
		g.stars[i] = newStar()
	}

	return g
}

func newStar() Star {
	return Star{
		x:  rand.Float64()*screenWidth - screenWidth/2,
		y:  rand.Float64()*screenHeight - screenHeight/2,
		z:  rand.Float64()*maxDepth + 1,
		pz: rand.Float64()*maxDepth + 1,
	}
}

func (g *Game) generateTextPoints(message string) []TextPoint {

	meas := &font.Drawer{Face: g.fontFace}
	textWidth := meas.MeasureString(message).Ceil()
	ascent := g.fontFace.Metrics().Ascent.Ceil()
	descent := g.fontFace.Metrics().Descent.Ceil()
	textHeight := ascent + descent

	pad := 8
	wImg := textWidth + pad*2
	hImg := textHeight + pad*2

	rgba := image.NewRGBA(image.Rect(0, 0, wImg, hImg))

	d := &font.Drawer{
		Dst:  rgba,
		Src:  image.NewUniform(color.White),
		Face: g.fontFace,
	}

	d.Dot = fixed.P(pad, pad+ascent)
	d.DrawString(message)

	points := []TextPoint{}
	w, h := wImg, hImg

	for y := 0; y < h; y += 3 {
		for x := 0; x < w; x += 3 {
			_, _, _, a := rgba.At(x, y).RGBA()
			if a > 0 {
				points = append(points, TextPoint{
					x:  float64(x - w/2),
					y:  float64(y - h/2),
					z:  maxDepth * 1.2,
					pz: maxDepth * 1.2,
				})
			}
		}
	}

	return points
}

func (g *Game) Update() error {

	g.time += 0.016

	acceleration := 0.15

	// Aceleração suave
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.speed += acceleration
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.speed -= acceleration
	}

	// Limite físico
	if g.speed < 0.5 {
		g.speed = 0.5
	}
	if g.speed > maxSpeed {
		g.speed = maxSpeed
	}

	// Warp visual limitado (0 → 0.8)
	g.warpFactor = g.speed / maxSpeed
	if g.warpFactor > 0.8 {
		g.warpFactor = 0.8
	}

	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	// Hyperdrive trigger
	if !g.engaged && g.speed >= 6 {
		g.engaged = true
		g.textPoints = g.generateTextPoints("HYPERDRIVE ENGAGED")
		g.flashAlpha = 1.0
	}
	if g.engaged && g.speed <= 4.5 {
		g.engaged = false
		g.textPoints = g.generateTextPoints("HYPERDRIVE DISENGAGED")
		g.flashAlpha = 1.0
	}

	// Fade flash
	if g.flashAlpha > 0 {
		g.flashAlpha -= 0.04
		if g.flashAlpha < 0 {
			g.flashAlpha = 0
		}
	}

	// Update stars
	for i := range g.stars {
		g.stars[i].z -= g.speed
		if g.stars[i].z <= 1 {
			g.stars[i] = newStar()
			g.stars[i].z = maxDepth
			g.stars[i].pz = g.stars[i].z
		}
	}

	// Update text warp
	for i := range g.textPoints {
		accel := 1 + math.Pow((maxDepth-g.textPoints[i].z)/maxDepth, 2)*2
		g.textPoints[i].z -= g.speed * accel
		if g.textPoints[i].z <= 0.5 {
			g.textPoints[i].z = 0.5
		}
		g.textPoints[i].pz = g.textPoints[i].z + g.speed*2
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {

	g.canvas.Fill(color.RGBA{5, 5, 15, 255})

	cx := float64(screenWidth) / 2
	cy := float64(screenHeight) / 2

	// Shake controlado
	if g.speed > 6 {
		shake := math.Pow(g.speed-6, 1.2) * 2
		cx += (rand.Float64() - 0.5) * shake
		cy += (rand.Float64() - 0.5) * shake
	}

	// Stars
	for i := range g.stars {

		s := &g.stars[i]

		sx := (s.x / s.z) * 500
		sy := (s.y / s.z) * 500

		screenX := cx + sx
		screenY := cy + sy

		psx := (s.x / s.pz) * 500
		psy := (s.y / s.pz) * 500

		prevX := cx + psx
		prevY := cy + psy

		s.pz = s.z

		if screenX < 0 || screenX >= screenWidth ||
			screenY < 0 || screenY >= screenHeight {
			continue
		}

		brightness := uint8(255 - (s.z/maxDepth)*255)
		col := color.RGBA{brightness, brightness, brightness, 255}

		//ebitenutil.DrawLine(g.canvas, prevX,
		// prevY, screenX, screenY, col)

		vector.StrokeLine(
			g.canvas,
			float32(prevX),
			float32(prevY),
			float32(screenX),
			float32(screenY),
			1, // espessura
			col,
			false, // anti-alias (false = mais performance)
		)
	}

	// Text warp
	for i := range g.textPoints {

		p := &g.textPoints[i]

		sx := (p.x / p.z) * 500
		sy := (p.y / p.z) * 500

		screenX := cx + sx
		screenY := cy + sy

		psx := (p.x / p.pz) * 500
		psy := (p.y / p.pz) * 500

		prevX := cx + psx
		prevY := cy + psy

		alpha := uint8(math.Min(255, 400-(p.z/maxDepth)*400))
		col := color.RGBA{255, 255, 255, alpha}

		if screenX >= 0 && screenX < screenWidth &&
			screenY >= 0 && screenY < screenHeight {
			vector.StrokeLine(
				g.canvas,
				float32(prevX),
				float32(prevY),
				float32(screenX),
				float32(screenY),
				1, // espessura
				col,
				false, // anti-alias (false = mais performance)
			)
		}
	}

	opts := &ebiten.DrawRectShaderOptions{}
	opts.Images[0] = g.canvas
	opts.Uniforms = map[string]interface{}{
		"Time":  float32(g.time),
		"Speed": float32(g.warpFactor),
	}

	screen.DrawRectShader(screenWidth, screenHeight, g.shader, opts)

	// Flash overlay
	if g.flashAlpha > 0 {
		flash := ebiten.NewImage(screenWidth, screenHeight)
		flash.Fill(color.RGBA{
			255, 255, 255,
			uint8(g.flashAlpha * 255),
		})
		screen.DrawImage(flash, nil)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("INTERSTELLAR ABSOLUTE WARP")

	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
