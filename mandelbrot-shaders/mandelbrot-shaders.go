package main

import (
	"flag"
	_ "embed"
	"math"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

var (
	//go:embed mshader.go
	mshader_go []byte
)

type Point struct {
	x, y float64
}

// point in normalized coordinates: pixels to (-0.5, 0.5) range
func (g *Game) canvasPointNormalized(xc, yc int) Point {
	return Point{
		x: float64(xc)/float64(g.w)-0.5,
		y: float64(yc)/float64(g.h)-0.5,
	}
}



var iterTable []int = []int{
	20,30,50,100,200,300,500,1000,2000,3000,
	5000,10000,
}

var CmapDs [][]float32 = [][]float32{
	{0.0, 0.10, 0.20, 0.0},
	{0.0, 0.33, 0.66, 0.0},
	{0.30 ,0.2, 0.2, 0.0},
	{0.8, 0.9, 0.3, 0.0},
	{0.0, 0.15, 0.20, 0.0},
	{0.5, 0.2, 0.25, 0.0},
}

type Game struct {
	redraw bool 
	w, h int
	dx, dy float64
	x0, y0 float64
	offset float64
	maxiterIdx int

	cmapIdx int

	canvas *ebiten.Image

	dragging bool
	dragStart Point

	cx, cy int

	sh *ebiten.Shader
}

// advance iteration number by one bit, hard limit 13
func (g *Game) maxiterAdvance(direction int) {
	d := 0
	if direction > 0 {
		d = 1
	} else if direction < 0 {
		d = -1
	}
	g.maxiterIdx = (len(iterTable)+g.maxiterIdx+d)%(len(iterTable))
}

// reset view and iterations
func (g *Game) zeroView() {
	g.dx = 4.0
	g.dy = float64(g.h)/float64(g.w)*g.dx
	g.x0 = 0.0
	g.y0 = 0.0
	g.maxiterIdx=0
}

// change view by wheel offset (wy) and position of cursor (cx),
// used both for wheel and dragging
func (g *Game) changeView(wy float64, cx, cy int) {
	if g.dragging {
		p := g.canvasPointNormalized(cx, cy)
		a := p.x - g.dragStart.x
		b := p.y - g.dragStart.y
		g.x0 = g.x0 - a * g.dx
		g.y0 = g.y0 - b * g.dy
		g.dragStart = p
	} else {
		p := g.canvasPointNormalized(cx, cy)

		if wy >= 10 {
			wy = 9
		}
		dx_new := g.dx*(1 - wy/10)
		dy_new := g.dy*(1 - wy/10)

		x0_new := p.x*(g.dx-dx_new) + g.x0
		y0_new := p.y*(g.dy-dy_new) + g.y0

		g.dx = dx_new
		g.dy = dy_new
		g.x0 = x0_new
		g.y0 = y0_new
	}
}

func (g *Game) advanceCmap() {
	g.cmapIdx = (g.cmapIdx + 1) % (len(CmapDs))
}

func (g *Game) Update() error {

	g.cx, g.cy = ebiten.CursorPosition()
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyC):
		g.advanceCmap()
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketRight):
		g.maxiterAdvance(1)
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft):
		g.maxiterAdvance(-1)
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		g.dragging = true
		g.dragStart = g.canvasPointNormalized(g.cx, g.cy)
	case inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft):
		g.dragging = false
	case inpututil.IsKeyJustPressed(ebiten.KeyR):
		g.zeroView()
	}

	_, wy := ebiten.Wheel()
	if wy != 0 || g.dragging {
		g.changeView(wy, g.cx, g.cy)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawRectShaderOptions{}
	op.Uniforms = map[string]any{
		"Size": []float32{float32(g.w), float32(g.h)},
		"Extent": []float32{float32(g.dx), float32(g.dy)},
		"Center": []float32{float32(g.x0), float32(g.y0)},
		"CmapD": CmapDs[g.cmapIdx],
		"Maxiter": iterTable[g.maxiterIdx],
	}
	screen.DrawRectShader(g.w, g.h, g.sh, op)

	a, b := g.x0-g.dx/2, g.x0+g.dx/2
	c, d := g.y0-g.dy/2, g.y0+g.dy/2
	zoom := math.Log10(1/g.dx)
	p := g.canvasPointNormalized(g.cx, g.cy)
	x := g.dx*p.x+g.x0
	y := g.dy*p.y+g.y0
	maxiter := iterTable[g.maxiterIdx]
	s := fmt.Sprintf("(%f, %f) x (%f, %f), iter %d, zoom 10^%f, at (%e, %e), palette #%d", a, b, c, d, maxiter, zoom, x, y, g.cmapIdx)
	ebitenutil.DebugPrint(screen, s)
}

func (g *Game) Layout(ow, oh int) (sw, sh int) {
	return g.w, g.h
}

func NewGame(w, h int) *Game {
	g := Game{w: w, h: h}
	g.zeroView()
	g.canvas = ebiten.NewImage(w,h)
	g.redraw = true
	
	var err error
	g.sh, err = ebiten.NewShader(mshader_go)
	if err != nil {
		panic(err)
	}

	return &g
}


func main() {
	flagW := flag.Int("w", 800, "width")
	flagH := flag.Int("h", 600, "height")
	flag.Parse()
	w := *flagW
	h := *flagH
	g := NewGame(w, h)

	ebiten.SetWindowSize(w, h)
	

	if err := ebiten.RunGame(g); err != nil {
		panic(err)
	}
}
